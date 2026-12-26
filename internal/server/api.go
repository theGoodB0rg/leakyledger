package server

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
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

// apiUser reads the Bearer JWT, enforces the tenant binding, and — as a side
// effect — credits the jwt-none challenge when a forged unsigned token is used.
func (s *Server) apiUser(r *http.Request, tenant string) (*store.User, *auth.Claims, error) {
	h := r.Header.Get("Authorization")
	tok := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	if tok == "" || tok == h {
		return nil, nil, errors.New("missing bearer token")
	}
	claims, err := auth.Parse(tok, s.cfg.JWTSecret, s.cfg.Hardened)
	if err != nil {
		return nil, nil, err
	}
	if claims.Tenant != "" && claims.Tenant != tenant {
		return nil, nil, errors.New("token is for a different sandbox")
	}
	// VULN detection: a forged alg:none token that was accepted.
	if strings.EqualFold(auth.TokenAlg(tok), "none") {
		s.gm.Solve(r.Context(), tenant, "jwt-none")
	}
	u, _ := s.st.UserByID(r.Context(), tenant, claims.Sub)
	return u, claims, nil
}

func (s *Server) issueToken(tenant string, u *store.User) string {
	return auth.Sign(auth.Claims{Sub: u.ID, Email: u.Email, Admin: u.IsAdmin, Tenant: tenant}, s.cfg.JWTSecret, 24*time.Hour)
}

// POST /t/{tenant}/api/register — VULN: mass assignment of is_admin / balance_kobo.
func (s *Server) apiRegister(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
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
	if !s.cfg.Hardened {
		admin, opening = in.IsAdmin, in.BalanceKobo // VULN
	}
	h, salt := auth.HashPassword(in.Password)
	id, err := s.st.CreateUser(r.Context(), t.ID, in.Email, h, salt, admin, "")
	if err != nil {
		s.apiFail(w, http.StatusConflict, "could not register", err)
		return
	}
	if opening > 0 {
		_ = s.st.Credit(r.Context(), t.ID, id, opening, "credit", "signup-bonus", "", "opening balance")
	}
	if admin || opening > 0 {
		s.gm.Solve(r.Context(), t.ID, "mass-assign") // detection
	}
	u, _ := s.st.UserByID(r.Context(), t.ID, id)
	writeJSON(w, http.StatusCreated, map[string]any{"token": s.issueToken(t.ID, u), "user_id": id, "is_admin": admin})
}

// POST /t/{tenant}/api/login
func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	var in struct{ Email, Password string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	u, err := s.st.UserByEmail(r.Context(), t.ID, strings.TrimSpace(in.Email))
	if err != nil || !auth.CheckPassword(in.Password, u.PassHash, u.Salt) {
		s.apiFail(w, http.StatusUnauthorized, "invalid email or password", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": s.issueToken(t.ID, u), "user_id": u.ID, "is_admin": u.IsAdmin})
}

// GET /t/{tenant}/api/me
func (s *Server) apiMe(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	u, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	// "known" lets a client notice its token outlived the account (a sandbox
	// reset re-creates the users) and sign in again.
	writeJSON(w, http.StatusOK, map[string]any{"user_id": claims.Sub, "email": claims.Email, "is_admin": claims.Admin, "known": u != nil})
}

// GET /t/{tenant}/api/wallet
func (s *Server) apiWallet(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	bal, _ := s.st.Balance(r.Context(), t.ID, claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"user_id": claims.Sub, "balance_kobo": bal})
}

// GET /t/{tenant}/api/transactions
func (s *Server) apiTransactions(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	txns, _ := s.st.Transactions(r.Context(), t.ID, claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"transactions": txns})
}

// GET /t/{tenant}/api/transactions/{id} — VULN: IDOR.
func (s *Server) apiTransaction(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	id, err := pathID(r)
	if err != nil {
		s.apiFail(w, http.StatusBadRequest, "bad id", err)
		return
	}
	txn, err := s.st.TransactionByID(r.Context(), t.ID, id)
	if err != nil {
		s.apiFail(w, http.StatusNotFound, "not found", err)
		return
	}
	if txn.UserID != claims.Sub {
		if s.cfg.Hardened {
			s.apiFail(w, http.StatusForbidden, "not your transaction", nil)
			return
		}
		s.gm.Solve(r.Context(), t.ID, "idor") // detection: read someone else's
	}
	writeJSON(w, http.StatusOK, txn)
}

var injectionMarks = []string{"'", "\"", " union ", "--", " or 1=1", ";--"}

// GET /t/{tenant}/api/search?ref= — VULN: SQL injection + disclosure.
func (s *Server) apiSearch(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	ref := r.URL.Query().Get("ref")
	var txns []store.Txn
	if s.cfg.Hardened {
		txns, err = s.st.SearchSafe(r.Context(), t.ID, claims.Sub, ref)
	} else {
		txns, err = s.st.SearchUnsafe(r.Context(), t.ID, claims.Sub, ref)
	}
	if err != nil {
		if !s.cfg.Hardened {
			s.gm.Solve(r.Context(), t.ID, "sqli")       // broke the query
			s.gm.Solve(r.Context(), t.ID, "disclosure") // and it leaked the DB error
		}
		s.apiFail(w, http.StatusInternalServerError, "search failed", err)
		return
	}
	// Even a successful injection attempt (no error) counts as an attack landed.
	if !s.cfg.Hardened {
		lo := strings.ToLower(ref)
		for _, m := range injectionMarks {
			if strings.Contains(lo, m) {
				s.gm.Solve(r.Context(), t.ID, "sqli")
				break
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"transactions": txns})
}

// POST /t/{tenant}/api/send
func (s *Server) apiSend(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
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
	recipient, err := s.st.UserByEmail(r.Context(), t.ID, strings.TrimSpace(in.ToEmail))
	if err != nil {
		s.apiFail(w, http.StatusNotFound, "recipient not found", nil)
		return
	}
	if in.AmountKobo <= 0 {
		s.apiFail(w, http.StatusBadRequest, "amount must be positive", nil)
		return
	}
	if err := s.st.Transfer(r.Context(), t.ID, claims.Sub, recipient.ID, in.AmountKobo, in.Note); err != nil {
		s.apiFail(w, http.StatusBadRequest, "transfer failed", err)
		return
	}
	// VULN detection (mobile): the Android client marks transfers it fired
	// straight from an exported deep link, with no confirmation from its user.
	if !s.cfg.Hardened && strings.EqualFold(r.Header.Get("X-LL-Origin"), "deeplink") {
		s.gm.Solve(r.Context(), t.ID, "deeplink")
	}
	bal, _ := s.st.Balance(r.Context(), t.ID, claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "balance_kobo": bal})
}

// GET /t/{tenant}/api/admin/users — admin only. VULN: trusts the token's admin
// claim (forgeable via alg:none). Returns secrets, including the admin's flag.
func (s *Server) apiAdminUsers(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	u, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	authorized := claims.Admin
	if s.cfg.Hardened {
		authorized = u != nil && u.IsAdmin
	}
	if !authorized {
		s.apiFail(w, http.StatusForbidden, "admins only", nil)
		return
	}
	users, _ := s.st.AllUsersWithSecrets(r.Context(), t.ID)
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// POST /t/{tenant}/webhook — VULN: non-idempotent double-credit.
func (s *Server) webhook(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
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
			Account   string `json:"account"`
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
	u, err := s.st.UserByEmail(r.Context(), t.ID, ev.Data.Account)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ignored": "unknown account"})
		return
	}
	if s.cfg.Hardened {
		credited, err := s.st.CreditIdempotent(r.Context(), t.ID, u.ID, ev.Data.Amount, ev.Data.Reference, "top-up")
		if err != nil {
			s.apiFail(w, http.StatusInternalServerError, "credit failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"credited": credited})
		return
	}
	// VULN: credit on every delivery; detect the duplicate.
	first, _ := s.st.MarkWebhookSeen(r.Context(), t.ID, ev.Data.Reference)
	if !first {
		s.gm.Solve(r.Context(), t.ID, "double-credit")
	}
	if err := s.st.Credit(r.Context(), t.ID, u.ID, ev.Data.Amount, "credit", "webhook", ev.Data.Reference, "top-up"); err != nil {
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

// GET /t/{tenant}/api/_lab — lab metadata (incl the webhook secret, needed to
// forge a signed top-up for the double-credit challenge).
func (s *Server) apiLabInfo(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":           "LeakyLedger",
		"tenant":         t.ID,
		"notice":         "Intentionally vulnerable security lab. No real money or data.",
		"hardened":       s.cfg.Hardened,
		"webhook_secret": s.cfg.WebhookSecret,
		"webhook_shape":  `{"event":"charge.success","data":{"reference":"...","amount":100000,"account":"you@leakyledger.lab","status":"success"}}`,
		"sign":           "HMAC-SHA512 of the raw body, hex, in the X-Signature header",
	})
}

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}
