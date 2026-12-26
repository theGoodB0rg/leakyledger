package server

import (
	"encoding/json"
	"net/http"
	"strings"
)

// GET /t/{tenant}/api/game/challenges — the player's board (mode, score, solves).
func (s *Server) gameChallenges(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	prog, err := s.gm.Progress(r.Context(), t.ID, t.Mode)
	if err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not load progress", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tenant":   t.ID,
		"alias":    t.Alias,
		"mode":     t.Mode,
		"progress": prog,
	})
}

// POST /t/{tenant}/api/game/flag {challenge, flag}
func (s *Server) gameSubmitFlag(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	var in struct{ Challenge, Flag string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		s.apiFail(w, http.StatusBadRequest, "invalid JSON", err)
		return
	}
	solved, err := s.gm.SubmitFlag(r.Context(), t.ID, in.Challenge, in.Flag)
	if err != nil {
		s.apiFail(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"solved": solved})
}

// GET /t/{tenant}/api/game/leaderboard
func (s *Server) gameLeaderboard(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	rows, err := s.gm.Leaderboard(r.Context(), t.ID, 20)
	if err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not load leaderboard", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"leaderboard": rows})
}

// POST /t/{tenant}/api/game/mode {mode: guided|realistic}
func (s *Server) gameMode(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	var in struct{ Mode string }
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in)
	if in.Mode != "guided" && in.Mode != "realistic" {
		s.apiFail(w, http.StatusBadRequest, "mode must be guided or realistic", nil)
		return
	}
	if err := s.st.SetTenantMode(r.Context(), t.ID, in.Mode); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not set mode", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mode": in.Mode})
}

// POST /t/{tenant}/api/game/alias {alias}
func (s *Server) gameAlias(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	var in struct{ Alias string }
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in)
	alias := strings.TrimSpace(in.Alias)
	if len(alias) > 24 {
		alias = alias[:24]
	}
	if err := s.st.SetTenantAlias(r.Context(), t.ID, alias); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not set alias", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alias": alias})
}

// POST /t/{tenant}/api/game/reset — wipe and re-seed this sandbox (keeps solves).
func (s *Server) gameReset(w http.ResponseWriter, r *http.Request) {
	t, ok := s.resolveTenant(w, r)
	if !ok {
		return
	}
	if err := s.st.ResetTenant(r.Context(), t.ID); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not reset", err)
		return
	}
	if err := s.seedTenant(r.Context(), t.ID); err != nil {
		s.apiFail(w, http.StatusInternalServerError, "could not reseed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
