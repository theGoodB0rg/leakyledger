package store

import (
	"context"
	"fmt"
)

// SearchUnsafe concatenates `ref` into the query — the classic SQL-injection
// sink. tenant and user_id are bound safely (they come from our own routing, not
// the attacker), but `ref` is attacker-controlled and concatenated, so a quote
// breaks out for error-based / UNION injection within the player's sandbox.
// DELIBERATE, documented vulnerability.
func (s *Store) SearchUnsafe(ctx context.Context, tenant string, userID int64, ref string) ([]Txn, error) {
	q := fmt.Sprintf(
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions
		 WHERE tenant=? AND user_id=? AND reference LIKE '%%%s%%'
		 ORDER BY id DESC LIMIT 100`, ref)
	rows, err := s.db.QueryContext(ctx, q, tenant, userID)
	if err != nil {
		return nil, err // the raw driver error is what leaks in vuln mode
	}
	return scanTxns(rows)
}

// SearchSafe is the fix: a fully parameterised query.
func (s *Store) SearchSafe(ctx context.Context, tenant string, userID int64, ref string) ([]Txn, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,user_id,kind,amount_kobo,counterpart,reference,note,created_at
		 FROM transactions
		 WHERE tenant=? AND user_id=? AND reference LIKE ?
		 ORDER BY id DESC LIMIT 100`, tenant, userID, "%"+ref+"%")
	if err != nil {
		return nil, err
	}
	return scanTxns(rows)
}
