// Package analytics is a small, first-party, privacy-respecting visitor counter
// that supports returning-visitor metrics across days.
//
// Privacy model (deliberate, and worth stating):
//   - First-party only. No third-party trackers, no ad networks.
//   - A visitor is identified by a RANDOM first-party id (a cookie the server
//     sets), which carries no personal data. It is stable across days so new vs
//     returning and retention can be measured — that is its whole job.
//   - Raw IP addresses and User-Agent strings are NEVER stored. An IP+UA is
//     hashed with a persistent secret only as a fallback id for no-JS clients
//     and bots (which do not keep cookies), and the hash is one-way.
//   - Do Not Track / Global Privacy Control are honoured: those visitors get a
//     daily-rotating id (counted, but not followable across days) and no cookie,
//     and there is an explicit opt-out.
//   - Stored per event: timestamp, visitor id, country (from the host's geo
//     header, not the IP), bot flag, browser-confirmed flag, path, source.
//   - A retention cap prunes old events.
package analytics

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Analytics struct {
	db     *sql.DB
	secret []byte
}

type Event struct {
	TS        time.Time
	Visitor   string
	Country   string
	Bot       bool
	Confirmed bool // browser-confirmed via the JS beacon
	Path      string
	Source    string // "page" | "beacon" | an external origin
}

func Open(path string) (*Analytics, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)"
	if path != ":memory:" {
		dsn += "&_pragma=journal_mode(WAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	secret, err := loadOrCreateSecret(db)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Analytics{db: db, secret: secret}, nil
}

// loadOrCreateSecret keeps a persistent hashing secret in the DB so the fallback
// id is stable across restarts (and is never hardcoded in source).
func loadOrCreateSecret(db *sql.DB) ([]byte, error) {
	var hexs string
	err := db.QueryRow(`SELECT v FROM meta WHERE k='secret'`).Scan(&hexs)
	if err == nil {
		return hex.DecodeString(hexs)
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	if _, err := db.Exec(`INSERT INTO meta(k,v) VALUES('secret',?)`, hex.EncodeToString(b)); err != nil {
		return nil, err
	}
	return b, nil
}

func (a *Analytics) Close() error { return a.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS meta (k TEXT PRIMARY KEY, v TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS events (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    ts        TIMESTAMP NOT NULL,
    visitor   TEXT NOT NULL,
    country   TEXT NOT NULL DEFAULT '',
    bot       INTEGER NOT NULL DEFAULT 0,
    confirmed INTEGER NOT NULL DEFAULT 0,
    path      TEXT NOT NULL DEFAULT '',
    source    TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_events_ts ON events(ts);
CREATE INDEX IF NOT EXISTS idx_events_visitor ON events(visitor);
`

// StableID is the one-way fallback id for clients that keep no cookie (no-JS
// visitors, bots). It is stable across days so returning bots/no-JS hits are not
// over-counted. ip and ua are used only here and never stored.
func (a *Analytics) StableID(ip, ua string) string {
	return "h:" + a.mac(ip+"|"+ua)
}

// DailyID is used for Do-Not-Track / opted-out visitors: it rotates daily, so
// the hit is counted but the person cannot be followed across days.
func (a *Analytics) DailyID(ip, ua string) string {
	return "d:" + a.mac(ip+"|"+ua+"|"+time.Now().UTC().Format("2006-01-02"))
}

func (a *Analytics) mac(msg string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(msg))
	return hex.EncodeToString(m.Sum(nil)[:8])
}

func (a *Analytics) Record(ctx context.Context, ev Event) error {
	if ev.TS.IsZero() {
		ev.TS = time.Now().UTC()
	}
	_, err := a.db.ExecContext(ctx,
		`INSERT INTO events(ts,visitor,country,bot,confirmed,path,source) VALUES(?,?,?,?,?,?,?)`,
		ev.TS.UTC(), ev.Visitor, ev.Country, b2i(ev.Bot), b2i(ev.Confirmed), ev.Path, ev.Source)
	return err
}

// Confirm marks a visitor's most recent event as browser-confirmed (human).
func (a *Analytics) Confirm(ctx context.Context, visitor string) {
	_, _ = a.db.ExecContext(ctx,
		`UPDATE events SET confirmed=1 WHERE id=(SELECT id FROM events WHERE visitor=? ORDER BY id DESC LIMIT 1)`, visitor)
}

// Prune drops events older than the retention window (data minimisation).
func (a *Analytics) Prune(ctx context.Context, keep time.Duration) {
	_, _ = a.db.ExecContext(ctx, `DELETE FROM events WHERE ts < ?`, time.Now().UTC().Add(-keep))
}

// ---- bot detection ----

var botMarks = []string{
	"bot", "crawl", "spider", "slurp", "bingpreview", "headless", "phantom",
	"curl", "wget", "python-requests", "go-http-client", "axios", "scrapy",
	"facebookexternalhit", "embedly", "monitor", "uptime", "pingdom",
	"lighthouse", "chrome-lighthouse", "dataprovider", "semrush", "ahrefs",
}

func IsBot(ua string) bool {
	if ua == "" {
		return true // no UA at all is almost always automated
	}
	l := strings.ToLower(ua)
	for _, m := range botMarks {
		if strings.Contains(l, m) {
			return true
		}
	}
	return false
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
