// Package auth handles passwords and tokens for LeakyLedger.
//
// It carries two DELIBERATE, documented weaknesses used by the lab:
//
//  1. Password hashing is a single unsalted-work-factor SHA-256 (fast, no
//     bcrypt/argon2), so leaked hashes crack trivially.
//  2. The JWT verifier accepts the "none" algorithm, so anyone can forge a token
//     with any claims (e.g. admin=true) and no signature.
//
// The hardened build (see the server's -hardened flag) rejects both.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// ---- passwords ----

// HashPassword returns a salt and a (deliberately weak) hash of the password.
func HashPassword(password string) (hash, salt string) {
	var b [8]byte
	_, _ = rand.Read(b[:])
	salt = hex.EncodeToString(b[:])
	return weakHash(salt, password), salt
}

// CheckPassword verifies a password against the stored salt and hash.
func CheckPassword(password, hash, salt string) bool {
	return hmac.Equal([]byte(weakHash(salt, password)), []byte(hash))
}

func weakHash(salt, password string) string {
	sum := sha256.Sum256([]byte(salt + password)) // VULN: fast hash, no work factor
	return hex.EncodeToString(sum[:])
}

// ---- JWT (hand-rolled, intentionally flawed) ----

type Claims struct {
	Sub    int64  `json:"sub"`
	Email  string `json:"email"`
	Admin  bool   `json:"admin"`
	Tenant string `json:"tenant,omitempty"`
	Exp    int64  `json:"exp"`
}

var ErrInvalidToken = errors.New("invalid token")

func b64(b []byte) string            { return base64.RawURLEncoding.EncodeToString(b) }
func unb64(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }

// Sign issues an HS256 token.
func Sign(c Claims, secret string, ttl time.Duration) string {
	c.Exp = time.Now().Add(ttl).Unix()
	header := b64([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadJSON, _ := json.Marshal(c)
	payload := b64(payloadJSON)
	signing := header + "." + payload
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	return signing + "." + b64(mac.Sum(nil))
}

// Parse verifies and decodes a token.
//
// VULN: when the header says `alg: none`, it accepts the token WITHOUT checking
// a signature — so a forged `{"alg":"none"}` token with any claims is honoured.
// When hardened is true, only HS256 with a valid signature is accepted.
func Parse(token, secret string, hardened bool) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil, ErrInvalidToken
	}
	headerJSON, err := unb64(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return nil, ErrInvalidToken
	}

	switch {
	case strings.EqualFold(header.Alg, "none"):
		if hardened {
			return nil, ErrInvalidToken // the fix: never accept "none"
		}
		// VULN: no signature required.
	case header.Alg == "HS256":
		if len(parts) != 3 {
			return nil, ErrInvalidToken
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(parts[0] + "." + parts[1]))
		want := b64(mac.Sum(nil))
		if !hmac.Equal([]byte(want), []byte(parts[2])) {
			return nil, ErrInvalidToken
		}
	default:
		return nil, ErrInvalidToken
	}

	payloadJSON, err := unb64(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var c Claims
	if err := json.Unmarshal(payloadJSON, &c); err != nil {
		return nil, ErrInvalidToken
	}
	if c.Exp != 0 && time.Now().Unix() > c.Exp {
		return nil, errors.New("token expired")
	}
	return &c, nil
}

// TokenAlg returns the "alg" from a token's header (e.g. "none", "HS256"),
// without verifying anything — used to detect the alg:none forgery.
func TokenAlg(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) < 1 {
		return ""
	}
	h, err := unb64(parts[0])
	if err != nil {
		return ""
	}
	var hdr struct {
		Alg string `json:"alg"`
	}
	_ = json.Unmarshal(h, &hdr)
	return hdr.Alg
}

// NewSessionToken returns a random opaque token for web sessions.
func NewSessionToken() string {
	var b [24]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
