package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/analytics"
)

const visitorCookie = "llvid"

// resolveVisitor returns a stable-ish visitor id and whether the client is a bot,
// honouring Do-Not-Track / GPC and opt-out. It may set the first-party cookie.
func (s *Server) resolveVisitor(w http.ResponseWriter, r *http.Request) (id string, bot bool) {
	ua := r.UserAgent()
	bot = analytics.IsBot(ua)
	ip := clientIP(r)

	if c, err := r.Cookie(visitorCookie); err == nil && c.Value != "" {
		return "c:" + c.Value, bot
	}
	if doNotTrack(r) {
		return s.an.DailyID(ip, ua), bot // DNT/GPC: counted, not followed, no cookie
	}
	if bot {
		return s.an.StableID(ip, ua), true // bots don't keep cookies; hash is stable
	}
	// A fresh human: mint a random first-party id and remember it.
	fresh := randomID()
	http.SetCookie(w, &http.Cookie{
		Name:     visitorCookie,
		Value:    fresh,
		Path:     "/",
		Expires:  time.Now().Add(365 * 24 * time.Hour),
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	return "c:" + fresh, false
}

func doNotTrack(r *http.Request) bool {
	return r.Header.Get("DNT") == "1" || r.Header.Get("Sec-GPC") == "1"
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// country resolves the visitor's country: the host/proxy geo header if present
// (most accurate, e.g. Cloudflare's CF-IPCountry), otherwise an offline lookup of
// the client IP in the embedded DB-IP database. The IP is used only here and is
// never stored.
func (s *Server) country(r *http.Request) string {
	for _, h := range []string{"CF-IPCountry", "Fly-Client-Country", "X-Vercel-IP-Country", "X-Country"} {
		if v := r.Header.Get(h); v != "" && v != "XX" {
			return strings.ToUpper(v)
		}
	}
	return s.cfg.Geo.Country(clientIP(r))
}

func randomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// analyticsMW records a page view for full page loads, and one "app opened"
// event each time the Android client starts a session.
func (s *Server) analyticsMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.an != nil {
			switch {
			case r.Method == http.MethodGet && isDocumentRequest(r):
				if page := pagePath(r.URL.Path); page != "" {
					id, bot := s.resolveVisitor(w, r)
					_ = s.an.Record(r.Context(), analytics.Event{
						Visitor: id, Country: s.country(r), Bot: bot, Path: page, Source: "page",
					})
				}
			case r.Method == http.MethodPost && isAppOpen(r):
				s.recordAppOpen(r)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// isDocumentRequest filters out the data fetches a single-page app makes while
// the user stays on the site (and link prefetches), leaving real page loads.
// Navigations inside the app are reported by the beacon instead.
func isDocumentRequest(r *http.Request) bool {
	if r.Header.Get("RSC") != "" || r.Header.Get("Next-Router-Prefetch") != "" || r.URL.Query().Has("_rsc") {
		return false
	}
	if p := r.Header.Get("Purpose"); p == "prefetch" || r.Header.Get("Sec-Purpose") != "" {
		return false
	}
	return true
}

// isAppOpen reports whether this is the Android client signing in, which it
// does once per app start.
func isAppOpen(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("X-Client"), "android/") &&
		strings.HasPrefix(r.URL.Path, "/t/") && strings.HasSuffix(r.URL.Path, "/api/login")
}

// recordAppOpen counts one Android session. The app sends a random install id
// it made up on first run (no device identifier), which plays the role the
// first-party cookie plays on the web: it tells a returning install from a new one.
func (s *Server) recordAppOpen(r *http.Request) {
	id := s.an.StableID(clientIP(r), r.UserAgent())
	if inst := r.Header.Get("X-Install"); installRe.MatchString(inst) {
		id = "a:" + inst
	}
	_ = s.an.Record(r.Context(), analytics.Event{
		Visitor: id, Country: s.country(r), Confirmed: true, Path: "/android", Source: "android",
	})
}

var installRe = regexp.MustCompile(`^[a-f0-9]{16,32}$`)

// POST|GET /api/collect — the browser beacon. Same-origin: confirms the page
// view as human. Cross-origin (e.g. the GitHub Pages demo): records one view.
// CORS is open for the beacon only.
func (s *Server) collect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if s.an == nil || doNotTrack(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	id, bot := s.resolveVisitor(w, r)
	if _, err := r.Cookie(visitorCookie); err == nil {
		// Same-origin visitor we already recorded a page view for: mark it human.
		s.an.Confirm(r.Context(), id)
		// The site also reports moves between its own pages, which never reach
		// the server as page loads.
		if page := pagePath(r.URL.Query().Get("nav")); page != "" {
			_ = s.an.Record(r.Context(), analytics.Event{
				Visitor: id, Country: s.country(r), Bot: bot, Confirmed: true, Path: page, Source: "page",
			})
		}
	} else {
		// Cross-origin beacon (no cookie): record a single confirmed view.
		path := r.URL.Query().Get("p")
		if path == "" {
			path = "/"
		}
		_ = s.an.Record(r.Context(), analytics.Event{
			Visitor: id, Country: s.country(r), Bot: bot, Confirmed: true, Path: path, Source: beaconSource(r),
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

func beaconSource(r *http.Request) string {
	if o := r.Header.Get("Origin"); o != "" {
		return o
	}
	return "beacon"
}

// GET /stats — the analytics dashboard. Requires ?token= when STATS_TOKEN is set;
// otherwise only loopback may view it.
func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	if s.an == nil {
		http.Error(w, "analytics disabled", http.StatusNotFound)
		return
	}
	if !s.statsAuthorized(r) {
		http.Error(w, "stats require a token", http.StatusForbidden)
		return
	}
	sum, err := s.an.Summary(r.Context())
	if err != nil {
		s.fail(w, http.StatusInternalServerError, "could not read analytics", err)
		return
	}
	s.render(w, "stats", map[string]any{"S": sum})
}

func (s *Server) statsAuthorized(r *http.Request) bool {
	if s.cfg.StatsToken != "" {
		return r.URL.Query().Get("token") == s.cfg.StatsToken
	}
	// No token configured: restrict to loopback so it isn't public by accident.
	ip := clientIP(r)
	return ip == "127.0.0.1" || ip == "::1"
}
