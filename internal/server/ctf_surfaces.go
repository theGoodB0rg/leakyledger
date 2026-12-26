package server

import (
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// ---- Support chat (stored XSS) ----

// GET /t/{tenant}/api/support
func (s *Server) supportList(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	if _, _, err := s.apiUser(r, t.ID); err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	msgs, _ := s.st.Messages(r.Context(), t.ID)
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

var xssMarks = []string{"<script", "onerror=", "onload=", "javascript:", "<img", "<svg", "onmouseover=", "<iframe"}

// POST /t/{tenant}/api/support {body}
func (s *Server) supportPost(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	var in struct{ Body string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	body := in.Body
	if s.cfg.Hardened {
		body = escapeHTML(body) // the fix: store/display escaped
	}
	if strings.TrimSpace(body) == "" {
		s.apiFail(w, http.StatusBadRequest, "empty message", nil)
		return
	}
	_, _ = s.st.AddMessage(r.Context(), t.ID, claims.Email, body)
	// a canned agent reply, so the thread reads like real support
	_, _ = s.st.AddMessage(r.Context(), t.ID, "Support agent", "Thanks for reaching out — a specialist will review your message shortly.")

	// VULN detection: a payload stored raw that the client renders unescaped.
	if !s.cfg.Hardened {
		lo := strings.ToLower(in.Body)
		for _, m := range xssMarks {
			if strings.Contains(lo, m) {
				s.gm.Solve(r.Context(), t.ID, "stored-xss")
				break
			}
		}
	}
	msgs, _ := s.st.Messages(r.Context(), t.ID)
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return r.Replace(s)
}

// ---- Profile + avatar fetch (SSRF, safely simulated) ----

// GET /t/{tenant}/api/profile
func (s *Server) profileGet(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	p, err := s.st.GetProfile(r.Context(), t.ID, claims.Sub)
	if err != nil {
		s.apiFail(w, http.StatusNotFound, "no profile", err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// POST /t/{tenant}/api/profile {display_name, avatar}
func (s *Server) profileSet(w http.ResponseWriter, r *http.Request) {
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
		DisplayName string `json:"display_name"`
		Avatar      string `json:"avatar"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	_ = s.st.SetProfile(r.Context(), t.ID, claims.Sub, in.DisplayName, in.Avatar)

	resp := map[string]any{"ok": true, "display_name": in.DisplayName, "avatar": in.Avatar}

	// VULN: the server "fetches" the avatar URL to verify it. We never make a
	// real outbound request (that would be a true SSRF relay); instead, if the
	// URL points somewhere internal, we reveal what such a fetch would expose.
	if in.Avatar != "" && !s.cfg.Hardened {
		if internalHost(in.Avatar) {
			s.gm.Solve(r.Context(), t.ID, "ssrf")
			resp["avatar_fetch"] = map[string]any{
				"reached":  "internal resource",
				"note":     "Your avatar fetcher reached an internal address. On a real system this leaks cloud metadata, internal APIs, and credentials.",
				"example":  "169.254.169.254/latest/meta-data/iam/security-credentials/",
				"instance": "leakyledger-internal",
			}
		} else {
			resp["avatar_fetch"] = map[string]any{"reached": "external url", "status": "ok"}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// internalHost reports whether a URL targets a private/internal address.
func internalHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if host == "" {
		return false
	}
	lo := strings.ToLower(host)
	if lo == "localhost" || strings.HasSuffix(lo, ".internal") || strings.HasSuffix(lo, ".local") ||
		lo == "metadata" || lo == "metadata.google.internal" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() ||
			host == "169.254.169.254"
	}
	return false
}

// ---- Rewards / promo (reuse abuse) ----

const promoCode = "WELCOME50"
const promoBonusKobo = 50000 // ₦500

// POST /t/{tenant}/api/promo {code}
func (s *Server) promoRedeem(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	_, claims, err := s.apiUser(r, t.ID)
	if err != nil {
		s.apiFail(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	var in struct{ Code string }
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in)
	if strings.TrimSpace(strings.ToUpper(in.Code)) != promoCode {
		s.apiFail(w, http.StatusBadRequest, "invalid code", nil)
		return
	}
	prior, _ := s.st.RedemptionCount(r.Context(), t.ID, claims.Sub, promoCode)
	if s.cfg.Hardened && prior > 0 {
		s.apiFail(w, http.StatusConflict, "code already redeemed", nil)
		return
	}
	_ = s.st.AddRedemption(r.Context(), t.ID, claims.Sub, promoCode)
	_ = s.st.Credit(r.Context(), t.ID, claims.Sub, promoBonusKobo, "credit", "promo", promoCode, "welcome bonus")
	if !s.cfg.Hardened && prior >= 1 {
		s.gm.Solve(r.Context(), t.ID, "promo-reuse") // claimed more than once
	}
	bal, _ := s.st.Balance(r.Context(), t.ID, claims.Sub)
	writeJSON(w, http.StatusOK, map[string]any{"redeemed": true, "times": prior + 1, "balance_kobo": bal})
}

// ---- Partner config (hard-coded mobile key) ----

// GET /t/{tenant}/api/partner/config — VULN: "authenticated" only by a shared
// key that ships inside the Android APK, so anyone who unpacks the app can call
// it. The hardened build removes the endpoint (a client can never keep a secret).
func (s *Server) partnerConfig(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	if s.cfg.Hardened || s.cfg.AppKey == "" {
		s.apiFail(w, http.StatusNotFound, "not found", nil)
		return
	}
	key := r.Header.Get("X-App-Key")
	if subtle.ConstantTimeCompare([]byte(key), []byte(s.cfg.AppKey)) != 1 {
		s.apiFail(w, http.StatusUnauthorized, "missing or invalid X-App-Key", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"partner":        "LeakyLedger Mobile",
		"settlement":     "T+1",
		"daily_limit":    500000000,
		"note":           "Internal partner configuration. Not for distribution.",
		"flag":           s.gm.Flag(t.ID, "apk-secret"),
		"flag_for":       "apk-secret",
		"how_you_got_in": "a key shipped inside the mobile app",
	})
}
