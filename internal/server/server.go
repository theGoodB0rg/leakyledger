// Package server is LeakyLedger's HTTP layer: a tenant-scoped JSON API for a
// deliberately vulnerable demo wallet, plus the challenge/scoring endpoints.
// Every player's sandbox lives under /t/{tenant}/...; a tenant is created and
// seeded on first touch. Each designed vulnerability is marked `VULN:` and the
// handler fires a challenge "solve" for the acting tenant when the exploit lands.
package server

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"net/http"
	"regexp"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/analytics"
	"github.com/theGoodB0rg/leakyledger/internal/game"
	"github.com/theGoodB0rg/leakyledger/internal/geo"
	"github.com/theGoodB0rg/leakyledger/internal/store"
	"github.com/theGoodB0rg/leakyledger/web"
)

type Config struct {
	Addr          string
	Hardened      bool
	JWTSecret     string
	WebhookSecret string
	GameSecret    string
	AppKey        string // the "secret" baked into the Android APK (apk-secret challenge)
	RatePerMin    int
	StatsToken    string
	Geo           *geo.Resolver
	AllowOrigin   string // CORS origin for the SPA (e.g. http://localhost:3000); "*" ok for a lab
	WebUpstream   string // the web frontend to serve everything else from (e.g. http://127.0.0.1:3000)
}

type Server struct {
	st  *store.Store
	gm  *game.Game
	an  *analytics.Analytics
	cfg Config
	tpl *template.Template
	web http.Handler // reverse proxy to the web frontend; nil when the API runs alone
}

func New(st *store.Store, gm *game.Game, an *analytics.Analytics, cfg Config) (*Server, error) {
	tpl, err := template.New("").Funcs(template.FuncMap{
		"since": func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04") },
	}).ParseFS(web.Templates, "templates/*.html")
	if err != nil {
		return nil, err
	}
	s := &Server{st: st, gm: gm, an: an, cfg: cfg, tpl: tpl}
	if cfg.WebUpstream != "" {
		if s.web, err = newWebProxy(cfg.WebUpstream); err != nil {
			return nil, err
		}
	}
	return s, nil
}

var tenantRe = regexp.MustCompile(`^[a-z0-9]{4,32}$`)

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// platform
	mux.HandleFunc("POST /api/new", s.newTenant)
	mux.HandleFunc("GET /api/catalog", s.catalog)

	// tenant-scoped vulnerable API
	mux.HandleFunc("POST /t/{tenant}/api/register", s.apiRegister)
	mux.HandleFunc("POST /t/{tenant}/api/login", s.apiLogin)
	mux.HandleFunc("GET /t/{tenant}/api/me", s.apiMe)
	mux.HandleFunc("GET /t/{tenant}/api/wallet", s.apiWallet)
	mux.HandleFunc("GET /t/{tenant}/api/transactions", s.apiTransactions)
	mux.HandleFunc("GET /t/{tenant}/api/transactions/{id}", s.apiTransaction) // IDOR
	mux.HandleFunc("GET /t/{tenant}/api/search", s.apiSearch)                 // SQLi
	mux.HandleFunc("POST /t/{tenant}/api/send", s.apiSend)
	mux.HandleFunc("POST /t/{tenant}/webhook", s.webhook)              // double-credit
	mux.HandleFunc("GET /t/{tenant}/api/admin/users", s.apiAdminUsers) // alg:none payoff
	mux.HandleFunc("GET /t/{tenant}/api/_lab", s.apiLabInfo)
	mux.HandleFunc("GET /t/{tenant}/api/support", s.supportList)  // stored XSS
	mux.HandleFunc("POST /t/{tenant}/api/support", s.supportPost) // stored XSS
	mux.HandleFunc("GET /t/{tenant}/api/profile", s.profileGet)
	mux.HandleFunc("POST /t/{tenant}/api/profile", s.profileSet)          // SSRF
	mux.HandleFunc("POST /t/{tenant}/api/promo", s.promoRedeem)           // promo reuse
	mux.HandleFunc("GET /t/{tenant}/api/partner/config", s.partnerConfig) // hard-coded APK key

	// tenant-scoped game
	mux.HandleFunc("GET /t/{tenant}/api/game/challenges", s.gameChallenges)
	mux.HandleFunc("POST /t/{tenant}/api/game/flag", s.gameSubmitFlag)
	mux.HandleFunc("GET /t/{tenant}/api/game/leaderboard", s.gameLeaderboard)
	mux.HandleFunc("POST /t/{tenant}/api/game/mode", s.gameMode)
	mux.HandleFunc("POST /t/{tenant}/api/game/alias", s.gameAlias)
	mux.HandleFunc("POST /t/{tenant}/api/game/reset", s.gameReset)

	// analytics + ops
	mux.HandleFunc("GET /api/collect", s.collect)
	mux.HandleFunc("POST /api/collect", s.collect)
	mux.HandleFunc("OPTIONS /api/collect", s.collect)
	mux.HandleFunc("GET /stats", s.stats)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/info", s.root)
	if s.web != nil {
		mux.Handle("/", s.web) // the site and the sandbox pages
	} else {
		mux.HandleFunc("GET /", s.root)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(mustSub(web.Static, "static"))))

	var h http.Handler = s.recoverer(mux)
	h = s.cors(h)
	h = s.analyticsMW(h)
	if s.cfg.RatePerMin > 0 {
		h = newRateLimiter(s.cfg.RatePerMin).middleware(h)
	}
	return h
}

func (s *Server) root(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":   "LeakyLedger",
		"notice": "Intentionally vulnerable security lab + CTF. No real money or data.",
		"start":  "POST /api/new to get your own sandbox, then use /t/{tenant}/...",
	})
}

// cors allows the SPA origin to call the API with credentials.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := s.cfg.AllowOrigin; o != "" {
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-App-Key, X-LL-Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// resolveTenant reads {tenant} from the path, creating + seeding it on first
// touch. Returns the tenant record and false (after writing an error) if the id
// is malformed.
func (s *Server) resolveTenant(w http.ResponseWriter, r *http.Request) (*store.Tenant, bool) {
	id := r.PathValue("tenant")
	if !tenantRe.MatchString(id) {
		s.apiFail(w, http.StatusBadRequest, "invalid sandbox id", nil)
		return nil, false
	}
	t, err := s.st.GetTenant(r.Context(), id)
	if err != nil { // not found -> create + seed this sandbox
		if err := s.st.CreateTenant(r.Context(), id, ""); err != nil {
			s.apiFail(w, http.StatusInternalServerError, "could not create sandbox", err)
			return nil, false
		}
		if err := s.seedTenant(r.Context(), id); err != nil {
			s.apiFail(w, http.StatusInternalServerError, "could not seed sandbox", err)
			return nil, false
		}
		t, _ = s.st.GetTenant(r.Context(), id)
	}
	s.st.TouchTenant(r.Context(), id)
	return t, true
}

// newTenant mints a fresh random sandbox and seeds it.
func (s *Server) newTenant(w http.ResponseWriter, r *http.Request) {
	id := newTenantID()
	if err := s.st.CreateTenant(r.Context(), id, ""); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not create sandbox", err)
		return
	}
	if err := s.seedTenant(r.Context(), id); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not seed sandbox", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"tenant": id,
		"base":   "/t/" + id,
		"demo":   map[string]string{"email": "you@leakyledger.lab", "password": "password"},
	})
}

func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"categories": game.Categories, "challenges": game.Catalog()})
}

func newTenantID() string {
	var b [5]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:]) // 10 hex chars
}

func (s *Server) Hardened() bool { return s.cfg.Hardened }
