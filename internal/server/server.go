// Package server is LeakyLedger's HTTP layer: the web pages and the JSON API of
// a deliberately vulnerable demo wallet. Every designed vulnerability is marked
// `VULN:` in the code and disabled when the server runs with -hardened.
package server

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/analytics"
	"github.com/theGoodB0rg/leakyledger/internal/geo"
	"github.com/theGoodB0rg/leakyledger/internal/store"
	"github.com/theGoodB0rg/leakyledger/web"
)

type Config struct {
	Addr          string
	Hardened      bool
	JWTSecret     string
	WebhookSecret string
	RatePerMin    int           // 0 = no rate limiting
	StatsToken    string        // if set, /stats requires ?token=
	Geo           *geo.Resolver // offline IP->country fallback (may be nil)
}

type Server struct {
	st  *store.Store
	an  *analytics.Analytics // may be nil
	cfg Config
	tpl *template.Template

	mu       sync.Mutex
	sessions map[string]int64 // web session token -> user id
}

func New(st *store.Store, an *analytics.Analytics, cfg Config) (*Server, error) {
	tpl, err := template.New("").Funcs(template.FuncMap{
		"naira": naira,
		"since": func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04") },
	}).ParseFS(web.Templates, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{st: st, an: an, cfg: cfg, tpl: tpl, sessions: map[string]int64{}}, nil
}

// naira formats integer kobo as ₦1,234.56.
func naira(kobo int64) string {
	neg := kobo < 0
	if neg {
		kobo = -kobo
	}
	whole := strconv.FormatInt(kobo/100, 10)
	var b strings.Builder
	for i, c := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	out := fmt.Sprintf("₦%s.%02d", b.String(), kobo%100)
	if neg {
		out = "-" + out
	}
	return out
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// web pages
	mux.HandleFunc("GET /{$}", s.landing)
	mux.HandleFunc("GET /register", s.registerPage)
	mux.HandleFunc("POST /register", s.registerSubmit)
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("POST /login", s.loginSubmit)
	mux.HandleFunc("POST /logout", s.logout)
	mux.HandleFunc("GET /dashboard", s.dashboard)
	mux.HandleFunc("POST /send", s.sendSubmit)
	mux.HandleFunc("GET /search", s.searchPage)
	mux.HandleFunc("GET /admin", s.adminPage)

	// JSON API
	mux.HandleFunc("POST /api/register", s.apiRegister)
	mux.HandleFunc("POST /api/login", s.apiLogin)
	mux.HandleFunc("GET /api/me", s.apiMe)
	mux.HandleFunc("GET /api/wallet", s.apiWallet)
	mux.HandleFunc("GET /api/transactions", s.apiTransactions)
	mux.HandleFunc("GET /api/transactions/{id}", s.apiTransaction) // VULN: IDOR
	mux.HandleFunc("GET /api/search", s.apiSearch)                 // VULN: SQLi
	mux.HandleFunc("POST /api/send", s.apiSend)
	mux.HandleFunc("POST /webhook", s.webhook)              // VULN: double-credit
	mux.HandleFunc("GET /api/admin/users", s.apiAdminUsers) // VULN: reachable via alg:none
	mux.HandleFunc("GET /api/_lab", s.apiLabInfo)

	// analytics
	mux.HandleFunc("GET /api/collect", s.collect)
	mux.HandleFunc("POST /api/collect", s.collect)
	mux.HandleFunc("OPTIONS /api/collect", s.collect)
	mux.HandleFunc("GET /analytics/optout", s.optout)
	mux.HandleFunc("GET /stats", s.stats)

	// static assets + health
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(mustSub(web.Static, "static"))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })

	var h http.Handler = s.recoverer(mux)
	h = s.analyticsMW(h)
	if s.cfg.RatePerMin > 0 {
		h = newRateLimiter(s.cfg.RatePerMin).middleware(h)
	}
	return h
}

// ---- sessions (web) ----

func (s *Server) setSession(w http.ResponseWriter, userID int64) {
	tok := newSessionToken()
	s.mu.Lock()
	s.sessions[tok] = userID
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "session", Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func (s *Server) clearSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		s.mu.Lock()
		delete(s.sessions, c.Value)
		s.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
}

func (s *Server) currentUser(r *http.Request) *store.User {
	c, err := r.Cookie("session")
	if err != nil {
		return nil
	}
	s.mu.Lock()
	id, ok := s.sessions[c.Value]
	s.mu.Unlock()
	if !ok {
		return nil
	}
	u, err := s.st.UserByID(r.Context(), id)
	if err != nil {
		return nil
	}
	return u
}

// ---- rendering & errors ----

func (s *Server) render(w http.ResponseWriter, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Hardened"] = s.cfg.Hardened
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// fail returns an error to the client. VULN: in vulnerable mode it includes the
// internal detail (disclosure); hardened mode returns a generic message.
func (s *Server) fail(w http.ResponseWriter, status int, public string, detail error) {
	if s.cfg.Hardened || detail == nil {
		http.Error(w, public, status)
		return
	}
	http.Error(w, public+": "+detail.Error(), status) // VULN: information disclosure
}

// recoverer turns a panic into a 500. VULN: in vulnerable mode the panic value
// (which may include internals) is written to the response.
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if s.cfg.Hardened {
					http.Error(w, "internal server error", http.StatusInternalServerError)
				} else {
					http.Error(w, fmt.Sprintf("internal server error: %v", rec), http.StatusInternalServerError)
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func (s *Server) Hardened() bool { return s.cfg.Hardened }

// Seed populates demo accounts if the store is empty. Returns nothing fatal.
func (s *Server) Seed(ctx context.Context) error { return seed(ctx, s.st) }
