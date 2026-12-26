// Package store is LeakyLedger's SQLite data layer. Every player gets an
// isolated sandbox identified by a tenant id, so one player's attacks never
// touch another's. Each data table carries a `tenant` column and every query is
// scoped by it — that is the OUTER isolation boundary. The deliberate
// vulnerabilities (IDOR, SQLi, mass assignment, double credit, …) still work
// INSIDE a tenant, which is the whole game.
//
// Money is always an int64 count of kobo (1 naira = 100 kobo) — never a float.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type User struct {
	ID        int64
	Email     string
	PassHash  string
	Salt      string
	IsAdmin   bool
	CreatedAt time.Time
}

type Txn struct {
	ID          int64
	UserID      int64
	Kind        string // "credit" | "debit"
	AmountKobo  int64
	Counterpart string
	Reference   string
	Note        string
	CreatedAt   time.Time
}

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	if path != ":memory:" {
		dsn += "&_pragma=journal_mode(WAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// DB exposes the handle so sibling packages (game) can share one database.
func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS tenants (
    tenant     TEXT PRIMARY KEY,
    mode       TEXT NOT NULL DEFAULT 'guided',   -- guided | realistic
    alias      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    last_seen  TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS users (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant       TEXT NOT NULL,
    email        TEXT NOT NULL,
    pass_hash    TEXT NOT NULL,
    salt         TEXT NOT NULL,
    is_admin     INTEGER NOT NULL DEFAULT 0,
    secret       TEXT NOT NULL DEFAULT '',       -- per-user secret (a flag lives here)
    display_name TEXT NOT NULL DEFAULT '',
    avatar       TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMP NOT NULL,
    UNIQUE(tenant, email)
);
CREATE TABLE IF NOT EXISTS messages (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant     TEXT NOT NULL,
    author     TEXT NOT NULL,
    body       TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS redemptions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant     TEXT NOT NULL,
    user_id    INTEGER NOT NULL,
    code       TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS wallets (
    user_id      INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    tenant       TEXT NOT NULL,
    balance_kobo INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS transactions (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant      TEXT NOT NULL,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind        TEXT NOT NULL,
    amount_kobo INTEGER NOT NULL,
    counterpart TEXT NOT NULL DEFAULT '',
    reference   TEXT NOT NULL DEFAULT '',
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS processed_refs (
    tenant     TEXT NOT NULL,
    reference  TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY(tenant, reference)
);
CREATE TABLE IF NOT EXISTS solves (
    tenant       TEXT NOT NULL,
    challenge_id TEXT NOT NULL,
    solved_at    TIMESTAMP NOT NULL,
    PRIMARY KEY(tenant, challenge_id)
);
CREATE INDEX IF NOT EXISTS idx_txn_tenant ON transactions(tenant, user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_users_tenant ON users(tenant);
`

// ---- tenants ----

type Tenant struct {
	ID        string
	Mode      string
	Alias     string
	CreatedAt time.Time
	LastSeen  time.Time
}

func (s *Store) CreateTenant(ctx context.Context, id, alias string) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO tenants(tenant,mode,alias,created_at,last_seen) VALUES(?,?,?,?,?)`,
		id, "guided", alias, now, now)
	return err
}

func (s *Store) GetTenant(ctx context.Context, id string) (*Tenant, error) {
	var t Tenant
	err := s.db.QueryRowContext(ctx,
		`SELECT tenant,mode,alias,created_at,last_seen FROM tenants WHERE tenant=?`, id).
		Scan(&t.ID, &t.Mode, &t.Alias, &t.CreatedAt, &t.LastSeen)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return &t, err
}

func (s *Store) TouchTenant(ctx context.Context, id string) {
	_, _ = s.db.ExecContext(ctx, `UPDATE tenants SET last_seen=? WHERE tenant=?`, time.Now().UTC(), id)
}

func (s *Store) SetTenantMode(ctx context.Context, id, mode string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tenants SET mode=? WHERE tenant=?`, mode, id)
	return err
}

func (s *Store) SetTenantAlias(ctx context.Context, id, alias string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tenants SET alias=? WHERE tenant=?`, alias, id)
	return err
}

// ResetTenant wipes one tenant's lab data (the caller re-seeds). Solves are kept.
func (s *Store) ResetTenant(ctx context.Context, tenant string) error {
	for _, q := range []string{
		`DELETE FROM transactions WHERE tenant=?`,
		`DELETE FROM processed_refs WHERE tenant=?`,
		`DELETE FROM messages WHERE tenant=?`,
		`DELETE FROM redemptions WHERE tenant=?`,
		`DELETE FROM wallets WHERE tenant=?`,
		`DELETE FROM users WHERE tenant=?`,
	} {
		if _, err := s.db.ExecContext(ctx, q, tenant); err != nil {
			return err
		}
	}
	return nil
}

// PruneTenants deletes tenants idle longer than keep (and their data cascades).
func (s *Store) PruneTenants(ctx context.Context, keep time.Duration) {
	cutoff := time.Now().UTC().Add(-keep)
	rows, err := s.db.QueryContext(ctx, `SELECT tenant FROM tenants WHERE last_seen < ?`, cutoff)
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		_ = s.ResetTenant(ctx, id)
		_, _ = s.db.ExecContext(ctx, `DELETE FROM solves WHERE tenant=?`, id)
		_, _ = s.db.ExecContext(ctx, `DELETE FROM tenants WHERE tenant=?`, id)
	}
}

// ---- users ----

func (s *Store) CreateUser(ctx context.Context, tenant, email, passHash, salt string, isAdmin bool, secret string) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users(tenant,email,pass_hash,salt,is_admin,secret,created_at) VALUES(?,?,?,?,?,?,?)`,
		tenant, email, passHash, salt, boolInt(isAdmin), secret, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	_, err = s.db.ExecContext(ctx, `INSERT INTO wallets(user_id,tenant,balance_kobo) VALUES(?,?,0)`, id, tenant)
	return id, err
}

func (s *Store) UserByEmail(ctx context.Context, tenant, email string) (*User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,created_at FROM users WHERE tenant=? AND email=?`, tenant, email))
}

func (s *Store) UserByID(ctx context.Context, tenant string, id int64) (*User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,created_at FROM users WHERE tenant=? AND id=?`, tenant, id))
}

func (s *Store) scanUser(row *sql.Row) (*User, error) {
	var u User
	var admin int
	if err := row.Scan(&u.ID, &u.Email, &u.PassHash, &u.Salt, &admin, &u.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.IsAdmin = admin != 0
	return &u, nil
}

// SetAdmin flips a user's admin bit (reachable via the mass-assignment bug).
func (s *Store) SetAdmin(ctx context.Context, tenant string, userID int64, admin bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET is_admin=? WHERE tenant=? AND id=?`, boolInt(admin), tenant, userID)
	return err
}

// AllUsers returns every user in a tenant, including hashes + secrets — the
// juicy result of the privilege-escalation / admin-dump challenge.
func (s *Store) AllUsers(ctx context.Context, tenant string) ([]User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,created_at FROM users WHERE tenant=? ORDER BY id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		var admin int
		if err := rows.Scan(&u.ID, &u.Email, &u.PassHash, &u.Salt, &admin, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.IsAdmin = admin != 0
		out = append(out, u)
	}
	return out, rows.Err()
}

// ---- wallets ----

func (s *Store) Balance(ctx context.Context, tenant string, userID int64) (int64, error) {
	var bal int64
	err := s.db.QueryRowContext(ctx, `SELECT balance_kobo FROM wallets WHERE tenant=? AND user_id=?`, tenant, userID).Scan(&bal)
	if err == sql.ErrNoRows {
		return 0, ErrNotFound
	}
	return bal, err
}

func (s *Store) Credit(ctx context.Context, tenant string, userID, amount int64, kind, counterpart, reference, note string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo+? WHERE tenant=? AND user_id=?`, amount, tenant, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO transactions(tenant,user_id,kind,amount_kobo,counterpart,reference,note,created_at)
		 VALUES(?,?,?,?,?,?,?,?)`,
		tenant, userID, kind, amount, counterpart, reference, note, time.Now().UTC()); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Transfer(ctx context.Context, tenant string, fromID, toID, amount int64, note string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var bal int64
	if err := tx.QueryRowContext(ctx, `SELECT balance_kobo FROM wallets WHERE tenant=? AND user_id=?`, tenant, fromID).Scan(&bal); err != nil {
		return err
	}
	if bal < amount {
		return errors.New("insufficient funds")
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo-? WHERE tenant=? AND user_id=?`, amount, tenant, fromID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo+? WHERE tenant=? AND user_id=?`, amount, tenant, toID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO transactions(tenant,user_id,kind,amount_kobo,counterpart,note,created_at) VALUES(?,?,?,?,?,?,?)`,
		tenant, fromID, "debit", amount, fmt.Sprintf("user:%d", toID), note, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO transactions(tenant,user_id,kind,amount_kobo,counterpart,note,created_at) VALUES(?,?,?,?,?,?,?)`,
		tenant, toID, "credit", amount, fmt.Sprintf("user:%d", fromID), note, now); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- transactions ----

func (s *Store) Transactions(ctx context.Context, tenant string, userID int64) ([]Txn, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions WHERE tenant=? AND user_id=? ORDER BY id DESC LIMIT 100`, tenant, userID)
	if err != nil {
		return nil, err
	}
	return scanTxns(rows)
}

// TransactionByID returns a transaction by id within the tenant, regardless of
// which in-lab user owns it — the IDOR is that the HANDLER must (but doesn't)
// check txn.UserID == caller.
func (s *Store) TransactionByID(ctx context.Context, tenant string, id int64) (*Txn, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions WHERE tenant=? AND id=?`, tenant, id)
	if err != nil {
		return nil, err
	}
	list, err := scanTxns(rows)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

func scanTxns(rows *sql.Rows) ([]Txn, error) {
	defer rows.Close()
	var out []Txn
	for rows.Next() {
		var t Txn
		if err := rows.Scan(&t.ID, &t.UserID, &t.Kind, &t.AmountKobo, &t.Counterpart, &t.Reference, &t.Note, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ---- idempotency (the money-path vulnerability) ----

func (s *Store) CreditIdempotent(ctx context.Context, tenant string, userID, amount int64, reference, note string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO processed_refs(tenant,reference,created_at) VALUES(?,?,?)`, tenant, reference, time.Now().UTC())
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, tx.Commit()
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo+? WHERE tenant=? AND user_id=?`, amount, tenant, userID); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO transactions(tenant,user_id,kind,amount_kobo,counterpart,reference,note,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		tenant, userID, "credit", amount, "webhook", reference, note, time.Now().UTC()); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// MarkWebhookSeen records a webhook reference for a tenant and reports whether
// it was new. Used in vulnerable mode purely to DETECT a duplicate delivery
// (the credit still happens either way); the hardened path uses CreditIdempotent.
func (s *Store) MarkWebhookSeen(ctx context.Context, tenant, reference string) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO processed_refs(tenant,reference,created_at) VALUES(?,?,?)`,
		tenant, reference, time.Now().UTC())
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// UserSecret is a user plus its per-user secret (where a flag may live).
type UserSecret struct {
	User
	Secret string
}

// AllUsersWithSecrets returns every account in a tenant including secrets — the
// payoff of the admin dump (the admin's secret carries a flag).
func (s *Store) AllUsersWithSecrets(ctx context.Context, tenant string) ([]UserSecret, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,secret,created_at FROM users WHERE tenant=? ORDER BY id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserSecret
	for rows.Next() {
		var u UserSecret
		var admin int
		if err := rows.Scan(&u.ID, &u.Email, &u.PassHash, &u.Salt, &admin, &u.Secret, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.IsAdmin = admin != 0
		out = append(out, u)
	}
	return out, rows.Err()
}

// ---- solves (challenge progress) ----

// RecordSolve marks a challenge solved for a tenant. Returns true the first time
// (so the caller can fire a "new solve" event / award points once).
func (s *Store) RecordSolve(ctx context.Context, tenant, challengeID string) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO solves(tenant,challenge_id,solved_at) VALUES(?,?,?)`,
		tenant, challengeID, time.Now().UTC())
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SolvedIDs lists the challenge ids a tenant has solved.
func (s *Store) SolvedIDs(ctx context.Context, tenant string) (map[string]time.Time, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT challenge_id,solved_at FROM solves WHERE tenant=?`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var id string
		var at time.Time
		if rows.Scan(&id, &at) == nil {
			out[id] = at
		}
	}
	return out, rows.Err()
}

// SolveCount returns how many challenges a tenant has solved (for leaderboards).
func (s *Store) solveCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tenant, COUNT(*) FROM solves GROUP BY tenant`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var t string
		var n int
		if rows.Scan(&t, &n) == nil {
			out[t] = n
		}
	}
	return out, rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
