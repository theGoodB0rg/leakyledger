package store

import (
	"context"
	"fmt"
)

// SearchUnsafe builds the query by string concatenation — the classic SQL
// injection sink. A quote in `ref` breaks out of the string literal, enabling
// error-based and UNION-based injection against the lab's own tables. This is a
// DELIBERATE, documented vulnerability; see docs/.
func (s *Store) SearchUnsafe(ctx context.Context, userID int64, ref string) ([]Txn, error) {
	q := fmt.Sprintf(
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions
		 WHERE user_id=%d AND reference LIKE '%%%s%%'
		 ORDER BY id DESC LIMIT 100`, userID, ref)
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err // the raw driver error is what leaks in vuln mode
	}
	return scanTxns(rows)
}

// SearchSafe is the fix: a parameterised query. The input can never change the
// query's structure.
func (s *Store) SearchSafe(ctx context.Context, userID int64, ref string) ([]Txn, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions
		 WHERE user_id=? AND reference LIKE ?
		 ORDER BY id DESC LIMIT 100`, userID, "%"+ref+"%")
	if err != nil {
		return nil, err
	}
	return scanTxns(rows)
}
