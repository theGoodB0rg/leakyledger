package server

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// newWebProxy forwards everything the API does not own to the web frontend (the
// Next.js server running beside this process), so the site, the sandboxes and
// the API share one origin: no CORS, first-party analytics, one URL to share.
func newWebProxy(upstream string) (http.Handler, error) {
	u, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	rp := httputil.NewSingleHostReverseProxy(u)
	rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, _ error) {
		// The frontend is still starting (or restarting). Ask browsers to retry
		// instead of showing a dead page.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Retry-After", "2")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(warmingUpPage))
	}
	return rp, nil
}

const warmingUpPage = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><meta http-equiv="refresh" content="2">
<title>LeakyLedger is waking up</title>
<style>body{margin:0;height:100vh;display:grid;place-items:center;background:#0b0d12;color:#e8edf4;font:16px system-ui,sans-serif}
p{color:#9aa4b2}</style></head><body><div style="text-align:center"><h1>LeakyLedger is waking up</h1>
<p>The lab sleeps when nobody is using it. This page reloads by itself in a moment.</p></div></body></html>`

// isAsset reports whether a path is a static file of the web frontend. Assets
// are not rate limited (one page load fetches dozens) and are not page views.
func isAsset(p string) bool {
	if strings.HasPrefix(p, "/_next/") || strings.HasPrefix(p, "/static/") {
		return true
	}
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return strings.Contains(p[i:], ".")
	}
	return false
}

// pagePath turns a request path into the page it shows, or "" when the request
// is not a page (API calls, assets, ops endpoints). Sandbox ids are folded into
// one name so per-player paths do not explode the analytics table.
func pagePath(p string) string {
	if isAsset(p) {
		return ""
	}
	for _, pre := range []string{"/api", "/healthz", "/analytics", "/stats", "/webhook", "/opengraph-image", "/twitter-image", "/icon", "/apple-icon"} {
		if p == pre || strings.HasPrefix(p, pre+"/") {
			return ""
		}
	}
	if rest, ok := strings.CutPrefix(p, "/t/"); ok {
		_, page, _ := strings.Cut(rest, "/")
		if page == "webhook" || page == "api" || strings.HasPrefix(page, "api/") {
			return ""
		}
		if page == "" {
			return "/t/:sandbox"
		}
		return "/t/:sandbox/" + strings.TrimSuffix(page, "/")
	}
	return p
}
