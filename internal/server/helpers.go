package server

import (
	"fmt"
	"net/http"
)

// render executes an embedded HTML template (used by /stats).
func (s *Server) render(w http.ResponseWriter, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// fail writes a plain error. VULN: vulnerable mode appends the internal detail.
func (s *Server) fail(w http.ResponseWriter, status int, public string, detail error) {
	if s.cfg.Hardened || detail == nil {
		http.Error(w, public, status)
		return
	}
	http.Error(w, public+": "+detail.Error(), status)
}

// recoverer turns a panic into a 500. VULN: vulnerable mode writes the panic
// value (which may include internals) to the response.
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
