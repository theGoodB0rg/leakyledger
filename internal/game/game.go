package game

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/store"
)

type Game struct {
	st     *store.Store
	secret []byte
}

func New(st *store.Store, secret string) *Game {
	return &Game{st: st, secret: []byte(secret)}
}

// Flag derives the per-tenant flag for a challenge. It is not stored anywhere a
// cross-tenant SQLi could read usefully: a leaked flag belongs to another
// tenant and will not validate for the submitter.
func (g *Game) Flag(tenant, challengeID string) string {
	mac := hmac.New(sha256.New, g.secret)
	mac.Write([]byte(tenant + ":" + challengeID))
	return "FLAG{" + hex.EncodeToString(mac.Sum(nil))[:16] + "}"
}

// Solve records an auto-detected solve. Returns true only the first time.
func (g *Game) Solve(ctx context.Context, tenant, challengeID string) bool {
	if _, ok := byID(challengeID); !ok {
		return false
	}
	first, err := g.st.RecordSolve(ctx, tenant, challengeID)
	return err == nil && first
}

// SubmitFlag validates a submitted flag and records the solve on success.
func (g *Game) SubmitFlag(ctx context.Context, tenant, challengeID, submitted string) (bool, error) {
	c, ok := byID(challengeID)
	if !ok || !c.Flag {
		return false, errors.New("not a flag challenge")
	}
	if strings.TrimSpace(submitted) != g.Flag(tenant, challengeID) {
		return false, nil
	}
	_, err := g.st.RecordSolve(ctx, tenant, challengeID)
	return err == nil, err
}

type ChallengeStatus struct {
	Challenge
	Solved   bool       `json:"solved"`
	SolvedAt *time.Time `json:"solved_at,omitempty"`
	Unlocked bool       `json:"unlocked"`
}

type Progress struct {
	Mode       string            `json:"mode"`
	Score      int               `json:"score"`
	MaxScore   int               `json:"max_score"`
	Solved     int               `json:"solved"`
	Total      int               `json:"total"`
	Challenges []ChallengeStatus `json:"challenges"`
}

// Progress computes a tenant's challenge board.
func (g *Game) Progress(ctx context.Context, tenant, mode string) (Progress, error) {
	solved, err := g.st.SolvedIDs(ctx, tenant)
	if err != nil {
		return Progress{}, err
	}
	p := Progress{Mode: mode, MaxScore: TotalPoints(), Total: len(catalog)}
	for _, c := range catalog {
		cs := ChallengeStatus{Challenge: c, Unlocked: unlocked(c, solved)}
		if at, ok := solved[c.ID]; ok {
			cs.Solved = true
			t := at
			cs.SolvedAt = &t
			p.Score += c.Points
			p.Solved++
		}
		p.Challenges = append(p.Challenges, cs)
	}
	return p, nil
}

func unlocked(c Challenge, solved map[string]time.Time) bool {
	for _, r := range c.Requires {
		if _, ok := solved[r]; !ok {
			return false
		}
	}
	return true
}

type LeaderRow struct {
	Rank   int    `json:"rank"`
	Alias  string `json:"alias"`
	Score  int    `json:"score"`
	Solved int    `json:"solved"`
	You    bool   `json:"you"`
}

// Leaderboard returns the top players plus the caller's own row if off-list.
func (g *Game) Leaderboard(ctx context.Context, you string, limit int) ([]LeaderRow, error) {
	all, err := g.st.AllSolves(ctx)
	if err != nil {
		return nil, err
	}
	aliases, _ := g.st.TenantAliases(ctx)

	type agg struct {
		tenant        string
		score, solved int
	}
	ranked := make([]agg, 0, len(all))
	for t, ids := range all {
		s := 0
		for _, id := range ids {
			s += Points(id)
		}
		ranked = append(ranked, agg{t, s, len(ids)})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].solved > ranked[j].solved
	})

	row := func(i int, a agg) LeaderRow {
		alias := aliases[a.tenant]
		if alias == "" {
			alias = "player-" + a.tenant[:min(6, len(a.tenant))]
		}
		return LeaderRow{Rank: i + 1, Alias: alias, Score: a.score, Solved: a.solved, You: a.tenant == you}
	}

	var out []LeaderRow
	youShown := false
	for i, a := range ranked {
		if limit <= 0 || i < limit {
			r := row(i, a)
			out = append(out, r)
			if r.You {
				youShown = true
			}
		} else if a.tenant == you {
			out = append(out, row(i, a)) // always include the caller
			youShown = true
			break
		}
	}
	_ = youShown
	return out, nil
}
