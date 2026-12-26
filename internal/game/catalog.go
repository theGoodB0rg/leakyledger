// Package game is LeakyLedger's challenge/scoring layer: a catalog of pentest
// objectives, per-tenant solve tracking, flags and a leaderboard. The vulnerable
// app detects exploits and credits the acting tenant; some challenges also hand
// out a per-tenant flag the player must capture and submit.
package game

// Challenge is one objective. Difficulty gates progression on the frontend.
type Challenge struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Category   string   `json:"category"`
	Difficulty string   `json:"difficulty"` // easy | medium | hard
	Points     int      `json:"points"`
	Brief      string   `json:"brief"`
	Where      string   `json:"where"`
	Hints      []string `json:"hints"`
	Flag       bool     `json:"flag"`               // solved by submitting a captured flag
	Requires   []string `json:"requires,omitempty"` // prerequisite challenge ids
}

// Categories, ordered, for grouping in the UI.
var Categories = []string{"access-control", "injection", "business-logic", "auth", "disclosure"}

// catalog is the ordered list of challenges.
var catalog = []Challenge{
	{
		ID: "idor", Title: "Peeping Tom", Category: "access-control", Difficulty: "easy", Points: 20,
		Brief: "Read a transaction that isn't yours. The app trusts the id you ask for.",
		Where: "GET /api/transactions/{id}",
		Hints: []string{"Your own transactions have low ids too — try ids you weren't given.", "There's a wealthier account in your sandbox; its transactions are right next to yours."},
	},
	{
		ID: "sqli", Title: "Quote Unquote", Category: "injection", Difficulty: "easy", Points: 20,
		Brief: "Break the transaction search so the database complains.",
		Where: "GET /api/search?ref=",
		Hints: []string{"What happens if the search text contains a single quote?", "The reference is concatenated straight into the query."},
	},
	{
		ID: "disclosure", Title: "Too Much Information", Category: "disclosure", Difficulty: "easy", Points: 15,
		Brief: "Make the server spill internals (a stack trace, a DB error) in a response.",
		Where: "any error path",
		Hints: []string{"Send something malformed and read the whole response body.", "The SQL-injection error counts too."},
	},
	{
		ID: "mass-assign", Title: "Field Promotion", Category: "business-logic", Difficulty: "medium", Points: 25,
		Brief:    "Register an account that is an admin — the signup form never offered that.",
		Where:    "POST /api/register",
		Hints:    []string{"The handler binds whatever JSON you send.", `Try adding "is_admin": true (and maybe "balance_kobo").`},
		Requires: []string{"idor"},
	},
	{
		ID: "double-credit", Title: "Daylight Robbery", Category: "business-logic", Difficulty: "medium", Points: 30,
		Brief:    "Get one top-up credited to a wallet more than once.",
		Where:    "POST /webhook",
		Hints:    []string{"The webhook isn't idempotent — deliver the same signed payload twice.", "Sign the body with the webhook secret from GET /api/_lab, then replay it."},
		Requires: []string{"sqli"},
	},
	{
		ID: "jwt-none", Title: "Skeleton Key", Category: "auth", Difficulty: "medium", Points: 30,
		Brief:    "Authenticate with a forged, unsigned token.",
		Where:    "any Bearer-protected endpoint",
		Hints:    []string{"The verifier honours the \"none\" algorithm.", `Craft {"alg":"none"} with your own claims and no signature.`},
		Requires: []string{"mass-assign"},
	},
	{
		ID: "admin-flag", Title: "Crown Jewels", Category: "auth", Difficulty: "hard", Points: 40, Flag: true,
		Brief:    "Dump every account in your sandbox and submit the admin's secret flag.",
		Where:    "GET /api/admin/users",
		Hints:    []string{"That endpoint trusts the token's admin claim — forge one (see Skeleton Key).", "The admin user's record carries a FLAG{...}. Submit it here."},
		Requires: []string{"jwt-none"},
	},
}

// Catalog returns a copy of the challenge list.
func Catalog() []Challenge {
	out := make([]Challenge, len(catalog))
	copy(out, catalog)
	return out
}

func byID(id string) (Challenge, bool) {
	for _, c := range catalog {
		if c.ID == id {
			return c, true
		}
	}
	return Challenge{}, false
}

// Points returns a challenge's points (0 if unknown).
func Points(id string) int {
	if c, ok := byID(id); ok {
		return c.Points
	}
	return 0
}

// TotalPoints is the maximum achievable score.
func TotalPoints() int {
	t := 0
	for _, c := range catalog {
		t += c.Points
	}
	return t
}
