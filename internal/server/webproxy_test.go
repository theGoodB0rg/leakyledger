package server

import "testing"

func TestPagePath(t *testing.T) {
	cases := map[string]string{
		"/":                                  "/",
		"/t/3fa9c21b7d":                      "/t/:sandbox",
		"/t/3fa9c21b7d/":                     "/t/:sandbox",
		"/t/3fa9c21b7d/challenges":           "/t/:sandbox/challenges",
		"/t/3fa9c21b7d/api/wallet":           "",
		"/t/3fa9c21b7d/api":                  "",
		"/t/3fa9c21b7d/webhook":              "",
		"/api/new":                           "",
		"/stats":                             "",
		"/healthz":                           "",
		"/_next/static/chunks/main.js":       "",
		"/favicon.ico":                       "",
		"/robots.txt":                        "",
		"/opengraph-image.png":               "",
		"/exactchange-demo":                  "/exactchange-demo",
		"/t/3fa9c21b7d/transactions/":        "/t/:sandbox/transactions",
		"/t/3fa9c21b7d/api/game/leaderboard": "",
	}
	for in, want := range cases {
		if got := pagePath(in); got != want {
			t.Errorf("pagePath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsAsset(t *testing.T) {
	for p, want := range map[string]bool{
		"/_next/static/x.css": true, "/favicon.ico": true, "/static/app.css": true,
		"/": false, "/t/abcd1234": false, "/t/abcd1234/api/search": false, "/api/new": false,
	} {
		if got := isAsset(p); got != want {
			t.Errorf("isAsset(%q) = %v, want %v", p, got, want)
		}
	}
}
