package store

import "context"

// AllSolves returns every tenant's solved challenge ids (for the leaderboard).
func (s *Store) AllSolves(ctx context.Context) (map[string][]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tenant, challenge_id FROM solves`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var t, c string
		if rows.Scan(&t, &c) == nil {
			out[t] = append(out[t], c)
		}
	}
	return out, rows.Err()
}

// TenantAliases maps tenant id -> display alias.
func (s *Store) TenantAliases(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tenant, alias FROM tenants`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var t, a string
		if rows.Scan(&t, &a) == nil {
			out[t] = a
		}
	}
	return out, rows.Err()
}
