package server

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/auth"
	"github.com/theGoodB0rg/leakyledger/internal/store"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// apiFail returns a JSON error. VULN: vulnerable mode includes the internal
// detail (disclosure); hardened mode returns only the public message.
func (s *Server) apiFail(w http.ResponseWriter, status int, public string, detail error) {
	m := map[string]string{"error": public}
	if !s.cfg.Hardened && detail != nil {
		m["detail"] = detail.Error()
	}
	writeJSON(w, status, m)
}

// apiUser reads the Bearer JWT and returns the claims plus the DB user (which
// may be nil if the token's subject does not exist — as with a forged token).
func (s *Server) apiUser(r *http.Request) (*store.User, *auth.Claims, error) {
	h := r.Header.Get("Authorization")
	tok := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	if tok == "" || tok == h {
		return nil, nil, errors.New("missing bearer token")
	}
	claims, err := auth.Parse(tok, s.cfg.JWTSecret, s.cfg.Hardened)
	if err != nil {
		return nil, nil, err
	}
	u, _ := s.st.UserByID(r.Context(), claims.Sub) // may be nil for forged subjects
	return u, claims, nil
}

func (s *Server) issueToken(u *store.User) string {
	return auth.Sign(auth.Claims{Sub: u.ID, Email: u.Email, Admin: u.IsAdmin}, s.cfg.JWTSecret, 24*time.Hour)
}

// POST /api/register — VULN: mass assignment of is_admin / balance_kobo.
func (s *Server) apiRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		IsAdmin     bool   `json:"is_admin"`
		BalanceKobo int64  `json:"balance_kobo"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	in.Email = strings.TrimSpace(in.Email)
	if in.Email == "" || in.Password == "" {
		s.apiFail(w, http.StatusBadRequest, "email and password are required", nil)
		return
	}
	admin, opening := false, int64(0)
	if !s.cfg.Hardened { // VULN: trust client-supplied privileged fields
		admin, opening = in.IsAdmin, in.BalanceKobo
	}
	h, salt := auth.HashPassword(in.Password)
	id, err := s.st.CreateUser(r.Context(), in.Email, h, salt, admin)
	if err != nil {
		s.apiFail(w, http.StatusConflict, "could not register", err)
		return
	}
	if opening > 0 {
		_ = s.st.Credit(r.Context(), id, opening, "credit", "signup-bonus", "", "opening balance")
	}
	u, _ := s.st.UserByID(r.Context(), id)
	writeJSON(w, http.StatusCreated, map[string]any{"token": s.issueToken(u), "user_id": id, "is_admin": admin})
}

// POST /api/login
func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	u, err := s.st.UserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if err != nil || !auth.CheckPassword(in.Password, u.PassHash, u.Salt) {
		s.apiFail(w, http.StatusUnauthorized, "invalid email or password", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": s.issueToken(u), "user_id": u.ID, "is_admin": u.IsAdmin})
}

// GET /api/me
func (s *Server) apiMe(w http.ResponseWriter, r *http.Request) {
	u, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_id": claims.Sub, "email": claims.Email, "is_admin": claims.Admin, "known_user": u != nil})
}

// GET /api/wallet
func (s *Server) apiWallet(w http.ResponseWriter, r *http.Request) {
	_, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	bal, _ := s.st.Balance(r.Context(), claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"user_id": claims.Sub, "balance_kobo": bal})
}

// GET /api/transactions — the caller's own transactions.
func (s *Server) apiTransactions(w http.ResponseWriter, r *http.Request) {
	_, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	txns, _ := s.st.Transactions(r.Context(), claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"transactions": txns})
}

// GET /api/transactions/{id} — VULN: broken object level authorization (IDOR).
func (s *Server) apiTransaction(w http.ResponseWriter, r *http.Request) {
	_, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	id, err := pathID(r)
	if err != nil {
		s.apiFail(w, http.StatusBadRequest, "bad id", err)
		return
	}
	t, err := s.st.TransactionByID(r.Context(), id)
	if err != nil {
		s.apiFail(w, http.StatusNotFound, "not found", err)
		return
	}
	// The fix: only the owner may read the transaction.
	if s.cfg.Hardened && t.UserID != claims.Sub {
		s.apiFail(w, http.StatusForbidden, "not your transaction", nil)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// GET /api/search?ref= — VULN: SQL injection (error-based) via ref.
func (s *Server) apiSearch(w http.ResponseWriter, r *http.Request) {
	_, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	ref := r.URL.Query().Get("ref")
	var txns []store.Txn
	if s.cfg.Hardened {
		txns, err = s.st.SearchSafe(r.Context(), claims.Sub, ref)
	} else {
		txns, err = s.st.SearchUnsafe(r.Context(), claims.Sub, ref)
	}
	if err != nil {
		s.apiFail(w, http.StatusInternalServerError, "search failed", err) // VULN: leaks DB error
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transactions": txns})
}

// POST /api/send {to_email, amount_kobo}
func (s *Server) apiSend(w http.ResponseWriter, r *http.Request) {
	_, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	var in struct {
		ToEmail    string `json:"to_email"`
		AmountKobo int64  `json:"amount_kobo"`
		Note       string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	recipient, err := s.st.UserByEmail(r.Context(), strings.TrimSpace(in.ToEmail))
	if err != nil {
		s.apiFail(w, http.StatusNotFound, "recipient not found", nil)
		return
	}
	if in.AmountKobo <= 0 {
		s.apiFail(w, http.StatusBadRequest, "amount must be positive", nil)
		return
	}
	if err := s.st.Transfer(r.Context(), claims.Sub, recipient.ID, in.AmountKobo, in.Note); err != nil {
		s.apiFail(w, http.StatusBadRequest, "transfer failed", err)
		return
	}
	bal, _ := s.st.Balance(r.Context(), claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "balance_kobo": bal})
}

// GET /api/admin/users — admin only. VULN: in vulnerable mode the gate trusts the
// token's admin claim, which an attacker forges with an alg:none JWT. Leaks every
// user's password hash too.
func (s *Server) apiAdminUsers(w http.ResponseWriter, r *http.Request) {
	u, claims, err := s.apiUser(r)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	authorized := claims.Admin
	if s.cfg.Hardened {
		authorized = u != nil && u.IsAdmin // the fix: trust the server, not the token
	}
	if !authorized {
		s.apiFail(w, http.StatusForbidden, "admins only", nil)
		return
	}
	users, _ := s.st.AllUsers(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// POST /webhook — the money path. Same shape ExactChange already signs, so the
// tool runs against this unchanged. VULN: vulnerable mode credits on every
// delivery (non-idempotent); hardened mode credits once per reference.
func (s *Server) webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	if err != nil {
		s.apiFail(w, http.StatusBadRequest, "read error", err)
		return
	}
	if !s.verifyWebhook(r.Header.Get("X-Signature"), body) {
		s.apiFail(w, http.StatusUnauthorized, "bad signature", nil)
		return
	}
	var ev struct {
		Event string `json:"event"`
		Data  struct {
			Reference string `json:"reference"`
			Amount    int64  `json:"amount"`
			Account   string `json:"account"` // the recipient's email
			Status    string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &ev); err != nil {
		s.apiFail(w, http.StatusBadRequest, "bad json", err)
		return
	}
	if ev.Event != "charge.success" || ev.Data.Status != "success" {
		writeJSON(w, http.StatusOK, map[string]any{"ignored": true})
		return
	}
	u, err := s.st.UserByEmail(r.Context(), ev.Data.Account)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ignored": "unknown account"})
		return
	}

	if s.cfg.Hardened {
		credited, err := s.st.CreditIdempotent(r.Context(), u.ID, ev.Data.Amount, ev.Data.Reference, "top-up")
		if err != nil {
			s.apiFail(w, http.StatusInternalServerError, "credit failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"credited": credited})
		return
	}
	// VULN: credits on every delivery — duplicates and replays double-pay.
	if err := s.st.Credit(r.Context(), u.ID, ev.Data.Amount, "credit", "webhook", ev.Data.Reference, "top-up"); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "credit failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"credited": true})
}

func (s *Server) verifyWebhook(sig string, body []byte) bool {
	mac := hmac.New(sha512.New, []byte(s.cfg.WebhookSecret))
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(sig), []byte(want))
}

// GET /api/_lab — describes the lab so clients (and the Android app) can show it.
func (s *Server) apiLabInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":     "LeakyLedger",
		"notice":   "Intentionally vulnerable security lab. No real money or data.",
		"hardened": s.cfg.Hardened,
		"vulns": []string{
			"non-idempotent webhook (double credit)",
			"IDOR on /api/transactions/{id}",
			"mass assignment on register (is_admin, balance_kobo)",
			"error-based SQL injection on /api/search",
			"verbose error disclosure",
			"JWT alg:none accepted",
		},
	})
}
