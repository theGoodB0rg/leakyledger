package auth_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/auth"
)

func TestPasswordRoundTrip(t *testing.T) {
	h, salt := auth.HashPassword("hunter2")
	if !auth.CheckPassword("hunter2", h, salt) {
		t.Fatal("correct password should verify")
	}
	if auth.CheckPassword("wrong", h, salt) {
		t.Fatal("wrong password must not verify")
	}
}

func TestJWTRoundTrip(t *testing.T) {
	tok := auth.Sign(auth.Claims{Sub: 7, Admin: true}, "secret", time.Hour)
	for _, hardened := range []bool{false, true} {
		c, err := auth.Parse(tok, "secret", hardened)
		if err != nil || c.Sub != 7 || !c.Admin {
			t.Fatalf("hardened=%v: a valid HS256 token must verify, got %v %v", hardened, c, err)
		}
	}
	if _, err := auth.Parse(tok, "WRONG", false); err == nil {
		t.Fatal("a wrong secret must fail HS256 verification")
	}
}

// The headline flaw and its fix: a forged alg:none token is honoured by the
// vulnerable verifier and rejected by the hardened one.
func TestAlgNone(t *testing.T) {
	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	forged := b64(`{"alg":"none","typ":"JWT"}`) + "." + b64(`{"sub":1,"admin":true,"exp":9999999999}`) + "."

	c, err := auth.Parse(forged, "secret", false)
	if err != nil || !c.Admin {
		t.Fatalf("vulnerable mode should accept the forged admin token, got %v %v", c, err)
	}
	if _, err := auth.Parse(forged, "secret", true); err == nil {
		t.Fatal("hardened mode must reject alg:none")
	}
}
