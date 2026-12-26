package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/theGoodB0rg/leakyledger/internal/auth"
	"github.com/theGoodB0rg/leakyledger/internal/store"
)

func (s *Server) landing(w http.ResponseWriter, r *http.Request) {
	s.render(w, "landing", map[string]any{"User": s.currentUser(r)})
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, "register", nil)
}

func (s *Server) registerSubmit(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email"))
	pw := r.FormValue("password")
	if email == "" || pw == "" {
		s.render(w, "register", map[string]any{"Error": "email and password are required"})
		return
	}
	if _, err := s.st.UserByEmail(r.Context(), email); err == nil {
		s.render(w, "register", map[string]any{"Error": "that email is already registered"})
		return
	}

	// VULN (mass assignment): the handler trusts whatever fields the client
	// sends. A crafted request can set is_admin or an opening balance that no
	// legitimate form offers. Hardened mode ignores these.
	admin := false
	var opening int64
	if !s.cfg.Hardened {
		admin = r.FormValue("is_admin") == "true" || r.FormValue("is_admin") == "on" || r.FormValue("is_admin") == "1"
		opening = parseNaira(r.FormValue("balance"))
	}

	h, salt := auth.HashPassword(pw)
	id, err := s.st.CreateUser(r.Context(), email, h, salt, admin)
	if err != nil {
		s.fail(w, http.StatusInternalServerError, "could not create account", err)
		return
	}
	if opening > 0 {
		_ = s.st.Credit(r.Context(), id, opening, "credit", "signup-bonus", "", "opening balance")
	}
	s.setSession(w, id)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, "login", nil)
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email"))
	pw := r.FormValue("password")
	u, err := s.st.UserByEmail(r.Context(), email)
	if err != nil || !auth.CheckPassword(pw, u.PassHash, u.Salt) {
		s.render(w, "login", map[string]any{"Error": "invalid email or password"})
		return
	}
	s.setSession(w, u.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.clearSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	bal, _ := s.st.Balance(r.Context(), u.ID)
	txns, _ := s.st.Transactions(r.Context(), u.ID)
	s.render(w, "dashboard", map[string]any{"User": u, "Balance": bal, "Txns": txns})
}

func (s *Server) sendSubmit(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	_ = r.ParseForm()
	to := strings.TrimSpace(r.FormValue("to"))
	amount := parseNaira(r.FormValue("amount"))
	recipient, err := s.st.UserByEmail(r.Context(), to)
	if err != nil {
		s.dashboardWith(w, r, u, "no user with that email")
		return
	}
	if amount <= 0 {
		s.dashboardWith(w, r, u, "enter an amount greater than zero")
		return
	}
	if err := s.st.Transfer(r.Context(), u.ID, recipient.ID, amount, r.FormValue("note")); err != nil {
		s.dashboardWith(w, r, u, err.Error())
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (s *Server) dashboardWith(w http.ResponseWriter, r *http.Request, u *store.User, errMsg string) {
	bal, _ := s.st.Balance(r.Context(), u.ID)
	txns, _ := s.st.Transactions(r.Context(), u.ID)
	s.render(w, "dashboard", map[string]any{"User": u, "Balance": bal, "Txns": txns, "Error": errMsg})
}

func (s *Server) searchPage(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	ref := r.URL.Query().Get("ref")
	bal, _ := s.st.Balance(r.Context(), u.ID)

	var txns []store.Txn
	var err error
	if s.cfg.Hardened {
		txns, err = s.st.SearchSafe(r.Context(), u.ID, ref)
	} else {
		txns, err = s.st.SearchUnsafe(r.Context(), u.ID, ref) // VULN: SQL injection
	}
	data := map[string]any{"User": u, "Balance": bal, "Txns": txns, "SearchRef": ref}
	if err != nil {
		// VULN: the raw DB error is surfaced (error-based SQLi + disclosure).
		if s.cfg.Hardened {
			data["Error"] = "search failed"
		} else {
			data["Error"] = "search failed: " + err.Error()
		}
	}
	s.render(w, "dashboard", data)
}

func (s *Server) adminPage(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if !u.IsAdmin {
		s.fail(w, http.StatusForbidden, "admins only", nil)
		return
	}
	users, _ := s.st.AllUsers(r.Context())
	s.render(w, "admin", map[string]any{"User": u, "Users": users})
}

// parseNaira turns "500" or "500.50" into kobo. Bad input yields 0.
func parseNaira(s string) int64 {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" {
		return 0
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int64(f*100 + 0.5)
	}
	return 0
}
