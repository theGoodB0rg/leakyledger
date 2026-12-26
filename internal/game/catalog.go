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
var Categories = []string{"access-control", "injection", "business-logic", "auth", "disclosure", "mobile"}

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
		ID: "stored-xss", Title: "Persistent Pest", Category: "injection", Difficulty: "medium", Points: 30,
		Brief:    "Post a support message that runs JavaScript when the conversation is viewed.",
		Where:    "POST /api/support (Support screen)",
		Hints:    []string{"The chat renders messages as HTML, unescaped.", "An <img src=x onerror=alert(1)> payload fires without a <script> tag."},
		Requires: []string{"sqli"},
	},
	{
		ID: "ssrf", Title: "Inside Job", Category: "access-control", Difficulty: "hard", Points: 35,
		Brief:    "Set your avatar to a URL the server fetches, and point it at something internal.",
		Where:    "POST /api/profile (Profile screen)",
		Hints:    []string{"The server fetches your avatar URL to 'verify' it.", "Try an internal address — 127.0.0.1, 169.254.169.254, or the API's own host."},
		Requires: []string{"idor"},
	},
	{
		ID: "promo-reuse", Title: "Double Dip", Category: "business-logic", Difficulty: "medium", Points: 25,
		Brief:    "Redeem a one-time welcome bonus more than once.",
		Where:    "POST /api/promo (Rewards screen)",
		Hints:    []string{"The code is WELCOME50. What stops you redeeming it twice?", "Nothing records that you already claimed it."},
		Requires: []string{"double-credit"},
	},
	{
		ID: "admin-flag", Title: "Crown Jewels", Category: "auth", Difficulty: "hard", Points: 40, Flag: true,
		Brief:    "Dump every account in your sandbox and submit the admin's secret flag.",
		Where:    "GET /api/admin/users",
		Hints:    []string{"That endpoint trusts the token's admin claim — forge one (see Skeleton Key).", "The admin user's record carries a FLAG{...}. Submit it here."},
		Requires: []string{"jwt-none"},
	},
	{
		ID: "apk-secret", Title: "Baked In", Category: "mobile", Difficulty: "medium", Points: 30, Flag: true,
		Brief: "The Android app ships with a key it treats as a secret. Pull it out of the APK, use it on the partner endpoint the app hides, and submit the flag it returns.",
		Where: "Android APK -> GET /api/partner/config",
		Hints: []string{"Open the APK in jadx (or run strings on classes.dex) and look at BuildConfig — the key starts with ll_live_.", "Send it as the X-App-Key header to /api/partner/config in your sandbox. The app's hidden diagnostics screen (tap the version 7 times) names the same endpoint."},
	},
	{
		ID: "deeplink", Title: "Link and Run", Category: "mobile", Difficulty: "medium", Points: 30,
		Brief:    "Make the Android app move money without its user confirming anything. It handles a link it should never trust.",
		Where:    "Android app deep link leakyledger://pay",
		Hints:    []string{"The app's manifest exports a handler for the leakyledger:// scheme. What does it do with ?to= and ?amount= ?", `With the app signed in: adb shell am start -a android.intent.action.VIEW -d "leakyledger://pay?to=victim@leakyledger.lab\&amount=100" — or put that link on any web page and tap it.`},
		Requires: []string{"apk-secret"},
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
