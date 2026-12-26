// Package store is LeakyLedger's SQLite-backed data layer: users, wallets and
// transactions for a (deliberately vulnerable) demo wallet.
//
// It intentionally exposes BOTH a safe and an unsafe variant of the operations
// that carry a designed vulnerability (idempotent vs non-idempotent credit,
// parameterised vs concatenated search). The server chooses between them with a
// single `-hardened` flag, so the same binary demonstrates the bug and its fix.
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

func (s *Store) Close() error { return s.db.Close() }

// Reset wipes all data (used by the public lab to roll back abuse periodically).
// The caller re-seeds afterwards.
func (s *Store) Reset(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM transactions; DELETE FROM processed_refs; DELETE FROM wallets; DELETE FROM users;`)
	return err
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    email      TEXT UNIQUE NOT NULL,
    pass_hash  TEXT NOT NULL,
    salt       TEXT NOT NULL,
    is_admin   INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS wallets (
    user_id     INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    balance_kobo INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS transactions (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind        TEXT NOT NULL,
    amount_kobo INTEGER NOT NULL,
    counterpart TEXT NOT NULL DEFAULT '',
    reference   TEXT NOT NULL DEFAULT '',
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS processed_refs (
    reference  TEXT PRIMARY KEY,
    created_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_txn_user ON transactions(user_id, id DESC);
`

// ---- users ----

func (s *Store) CreateUser(ctx context.Context, email, passHash, salt string, isAdmin bool) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users(email,pass_hash,salt,is_admin,created_at) VALUES(?,?,?,?,?)`,
		email, passHash, salt, boolInt(isAdmin), time.Now().UTC())
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	_, err = s.db.ExecContext(ctx, `INSERT INTO wallets(user_id,balance_kobo) VALUES(?,0)`, id)
	return id, err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,created_at FROM users WHERE email=?`, email))
}

func (s *Store) UserByID(ctx context.Context, id int64) (*User, error) {
	return s.scanUser(s.db.QueryRowContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,created_at FROM users WHERE id=?`, id))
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

// SetAdmin flips a user's admin bit. Reachable via the mass-assignment bug.
func (s *Store) SetAdmin(ctx context.Context, userID int64, admin bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET is_admin=? WHERE id=?`, boolInt(admin), userID)
	return err
}

func (s *Store) AllUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,email,pass_hash,salt,is_admin,created_at FROM users ORDER BY id`)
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

func (s *Store) Balance(ctx context.Context, userID int64) (int64, error) {
	var bal int64
	err := s.db.QueryRowContext(ctx, `SELECT balance_kobo FROM wallets WHERE user_id=?`, userID).Scan(&bal)
	if err == sql.ErrNoRows {
		return 0, ErrNotFound
	}
	return bal, err
}

// Credit adds to a balance and records a transaction, in one transaction.
func (s *Store) Credit(ctx context.Context, userID, amount int64, kind, counterpart, reference, note string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo+? WHERE user_id=?`, amount, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO transactions(user_id,kind,amount_kobo,counterpart,reference,note,created_at)
		 VALUES(?,?,?,?,?,?,?)`,
		userID, kind, amount, counterpart, reference, note, time.Now().UTC()); err != nil {
		return err
	}
	return tx.Commit()
}

// Transfer moves money between two users atomically (used by /send).
func (s *Store) Transfer(ctx context.Context, fromID, toID, amount int64, note string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var bal int64
	if err := tx.QueryRowContext(ctx, `SELECT balance_kobo FROM wallets WHERE user_id=?`, fromID).Scan(&bal); err != nil {
		return err
	}
	if bal < amount {
		return errors.New("insufficient funds")
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo-? WHERE user_id=?`, amount, fromID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo+? WHERE user_id=?`, amount, toID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO transactions(user_id,kind,amount_kobo,counterpart,note,created_at) VALUES(?,?,?,?,?,?)`,
		fromID, "debit", amount, fmt.Sprintf("user:%d", toID), note, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO transactions(user_id,kind,amount_kobo,counterpart,note,created_at) VALUES(?,?,?,?,?,?)`,
		toID, "credit", amount, fmt.Sprintf("user:%d", fromID), note, now); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- transactions ----

func (s *Store) Transactions(ctx context.Context, userID int64) ([]Txn, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions WHERE user_id=? ORDER BY id DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	return scanTxns(rows)
}

// TransactionByID returns a transaction regardless of owner. The IDOR is in the
// HANDLER, which must (but by default does not) check txn.UserID == caller.
func (s *Store) TransactionByID(ctx context.Context, id int64) (*Txn, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions WHERE id=?`, id)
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

func (s *Store) IsProcessed(ctx context.Context, reference string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM processed_refs WHERE reference=?`, reference).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) MarkProcessed(ctx context.Context, reference string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO processed_refs(reference,created_at) VALUES(?,?)`, reference, time.Now().UTC())
	return err
}

// CreditIdempotent credits only if the reference is new, atomically (the fix).
// Returns true if it credited, false if the reference was already processed.
func (s *Store) CreditIdempotent(ctx context.Context, userID, amount int64, reference, note string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO processed_refs(reference,created_at) VALUES(?,?)`, reference, time.Now().UTC())
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, tx.Commit() // already processed — do nothing
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance_kobo=balance_kobo+? WHERE user_id=?`, amount, userID); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO transactions(user_id,kind,amount_kobo,counterpart,reference,note,created_at) VALUES(?,?,?,?,?,?,?)`,
		userID, "credit", amount, "webhook", reference, note, time.Now().UTC()); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
