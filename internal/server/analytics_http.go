package server

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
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
		if c.Value == "optout" {
			return s.an.DailyID(ip, ua), bot // opted out: counted, not followed
		}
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

// analyticsMW records a page view for ordinary GET page requests.
func (s *Server) analyticsMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.an != nil && r.Method == http.MethodGet && isPageView(r.URL.Path) {
			id, bot := s.resolveVisitor(w, r)
			_ = s.an.Record(r.Context(), analytics.Event{
				Visitor: id, Country: s.country(r), Bot: bot, Path: r.URL.Path, Source: "page",
			})
		}
		next.ServeHTTP(w, r)
	})
}

func isPageView(p string) bool {
	if p == "/favicon.ico" {
		return false
	}
	for _, pre := range []string{"/static", "/api", "/healthz", "/analytics", "/stats", "/webhook"} {
		if p == pre || strings.HasPrefix(p, pre+"/") {
			return false
		}
	}
	return true
}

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

// GET /analytics/optout — stop following this browser across days.
func (s *Server) optout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: visitorCookie, Value: "optout", Path: "/",
		Expires: time.Now().Add(365 * 24 * time.Hour), HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<p style="font:16px system-ui;padding:40px">You're opted out of returning-visitor analytics on this site. <a href="/">Back</a></p>`))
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
	s.render(w, "stats", map[string]any{"S": sum, "User": s.currentUser(r)})
}

func (s *Server) statsAuthorized(r *http.Request) bool {
	if s.cfg.StatsToken != "" {
		return r.URL.Query().Get("token") == s.cfg.StatsToken
	}
	// No token configured: restrict to loopback so it isn't public by accident.
	ip := clientIP(r)
	return ip == "127.0.0.1" || ip == "::1"
}
