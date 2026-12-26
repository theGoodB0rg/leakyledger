package server

import (
	"context"

	"github.com/theGoodB0rg/leakyledger/internal/auth"
)

// seedTenant populates one player's sandbox: a demo account they log in as, a
// wealthy "victim" (the IDOR/transfer target), and an admin whose secret holds
// the flag for the Crown Jewels challenge.
func (s *Server) seedTenant(ctx context.Context, tenant string) error {
	mk := func(email, pw string, admin bool, openingKobo int64, secret string) error {
		h, salt := auth.HashPassword(pw)
		id, err := s.st.CreateUser(ctx, tenant, email, h, salt, admin, secret)
		if err != nil {
			return err
		}
		if openingKobo != 0 {
			return s.st.Credit(ctx, tenant, id, openingKobo, "credit", "opening", "", "opening balance")
		}
		return nil
	}

	adminFlag := s.gm.Flag(tenant, "admin-flag")
	if err := mk("admin@leakyledger.lab", "admin123", true, 0, adminFlag); err != nil {
		return err
	}
	if err := mk("victim@leakyledger.lab", "victim-password-9f3a", false, 250_000_000, ""); err != nil {
		return err // ₦2,500,000
	}
	return mk("you@leakyledger.lab", "password", false, 50_000, "") // ₦500 demo wallet
}
