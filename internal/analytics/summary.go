package analytics

import (
	"context"
	"time"
)

type CountryCount struct {
	Country string
	Count   int
}

type PathCount struct {
	Path  string
	Count int
}

type RecentHit struct {
	TS      time.Time
	Country string
	Bot     bool
	Path    string
}

type Summary struct {
	TotalViews     int
	UniqueVisitors int
	Humans         int // unique visitors not flagged as bots
	Bots           int
	Confirmed      int // unique visitors that ran the browser beacon
	Returning      int // visitors seen on more than one distinct day
	NewToday       int // visitors whose first-ever visit is today
	ReturningToday int // visitors active today who had visited before today
	Countries      []CountryCount
	TopPaths       []PathCount
	Recent         []RecentHit
	Since          time.Time
}

func (a *Analytics) Summary(ctx context.Context) (Summary, error) {
	var s Summary
	scalar := func(q string) int {
		var n int
		_ = a.db.QueryRowContext(ctx, q).Scan(&n)
		return n
	}
	s.TotalViews = scalar(`SELECT COUNT(*) FROM events`)
	s.UniqueVisitors = scalar(`SELECT COUNT(DISTINCT visitor) FROM events`)
	s.Humans = scalar(`SELECT COUNT(DISTINCT visitor) FROM events WHERE bot=0`)
	s.Bots = scalar(`SELECT COUNT(DISTINCT visitor) FROM events WHERE bot=1`)
	s.Confirmed = scalar(`SELECT COUNT(DISTINCT visitor) FROM events WHERE confirmed=1`)
	// Returning = came back on a different calendar day.
	s.Returning = scalar(`SELECT COUNT(*) FROM (SELECT visitor FROM events GROUP BY visitor HAVING COUNT(DISTINCT date(ts))>1)`)
	s.NewToday = scalar(`SELECT COUNT(*) FROM (SELECT visitor, MIN(date(ts)) f FROM events GROUP BY visitor HAVING f=date('now'))`)
	s.ReturningToday = scalar(`SELECT COUNT(*) FROM (SELECT visitor, MIN(date(ts)) f, MAX(date(ts)) l FROM events GROUP BY visitor HAVING l=date('now') AND f<date('now'))`)

	if rows, err := a.db.QueryContext(ctx,
		`SELECT country, COUNT(DISTINCT visitor) c FROM events GROUP BY country ORDER BY c DESC LIMIT 20`); err == nil {
		for rows.Next() {
			var c CountryCount
			if rows.Scan(&c.Country, &c.Count) == nil {
				if c.Country == "" {
					c.Country = "—"
				}
				s.Countries = append(s.Countries, c)
			}
		}
		rows.Close()
	}

	if rows, err := a.db.QueryContext(ctx,
		`SELECT path, COUNT(*) c FROM events GROUP BY path ORDER BY c DESC LIMIT 12`); err == nil {
		for rows.Next() {
			var p PathCount
			if rows.Scan(&p.Path, &p.Count) == nil {
				s.TopPaths = append(s.TopPaths, p)
			}
		}
		rows.Close()
	}

	if rows, err := a.db.QueryContext(ctx,
		`SELECT ts, country, bot, path FROM events ORDER BY id DESC LIMIT 25`); err == nil {
		for rows.Next() {
			var h RecentHit
			var bot int
			if rows.Scan(&h.TS, &h.Country, &bot, &h.Path) == nil {
				h.Bot = bot != 0
				s.Recent = append(s.Recent, h)
			}
		}
		rows.Close()
	}

	_ = a.db.QueryRowContext(ctx, `SELECT MIN(ts) FROM events`).Scan(&s.Since)
	return s, nil
}
