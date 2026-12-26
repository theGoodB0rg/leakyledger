package store

import (
	"context"
	"time"
)

// ---- support messages (stored-XSS surface) ----

type Message struct {
	ID        int64     `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"` // stored RAW — the frontend renders it unescaped (VULN)
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) AddMessage(ctx context.Context, tenant, author, body string) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO messages(tenant,author,body,created_at) VALUES(?,?,?,?)`,
		tenant, author, body, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return id, nil
}

func (s *Store) Messages(ctx context.Context, tenant string) ([]Message, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,author,body,created_at FROM messages WHERE tenant=? ORDER BY id ASC LIMIT 200`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Author, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ---- profile (SSRF avatar surface) ----

func (s *Store) SetProfile(ctx context.Context, tenant string, userID int64, displayName, avatar string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET display_name=?, avatar=? WHERE tenant=? AND id=?`,
		displayName, avatar, tenant, userID)
	return err
}

type Profile struct {
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
	Email       string `json:"email"`
}

func (s *Store) GetProfile(ctx context.Context, tenant string, userID int64) (*Profile, error) {
	var p Profile
	err := s.db.QueryRowContext(ctx,
		`SELECT email,display_name,avatar FROM users WHERE tenant=? AND id=?`, tenant, userID).
		Scan(&p.Email, &p.DisplayName, &p.Avatar)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ---- promo redemptions (reuse-abuse surface) ----

func (s *Store) AddRedemption(ctx context.Context, tenant string, userID int64, code string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO redemptions(tenant,user_id,code,created_at) VALUES(?,?,?,?)`,
		tenant, userID, code, time.Now().UTC())
	return err
}

func (s *Store) RedemptionCount(ctx context.Context, tenant string, userID int64, code string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM redemptions WHERE tenant=? AND user_id=? AND code=?`, tenant, userID, code).Scan(&n)
	return n, err
}
