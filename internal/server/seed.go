package server

import (
	"context"
	"errors"

	"github.com/theGoodB0rg/leakyledger/internal/auth"
	"github.com/theGoodB0rg/leakyledger/internal/store"
)

// seed creates the demo accounts once. The "victim" holds a juicy balance so the
// IDOR / privilege-escalation / double-spend demos have an obvious target.
func seed(ctx context.Context, st *store.Store) error {
	if _, err := st.UserByEmail(ctx, demoEmail); err == nil {
		return nil // already seeded
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}

	mk := func(email, pw string, admin bool, openingKobo int64) error {
		h, salt := auth.HashPassword(pw)
		id, err := st.CreateUser(ctx, email, h, salt, admin)
		if err != nil {
			return err
		}
		if openingKobo != 0 {
			return st.Credit(ctx, id, openingKobo, "credit", "opening", "", "opening balance")
		}
		return nil
	}

	if err := mk("admin@leakyledger.lab", "admin123", true, 0); err != nil {
		return err
	}
	if err := mk("victim@leakyledger.lab", "victim-password-9f3a", false, 250_000_000); err != nil {
		return err // ₦2,500,000
	}
	return mk(demoEmail, "password", false, 50_000) // ₦500 demo wallet
}

const demoEmail = "you@leakyledger.lab"
