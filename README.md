# LeakyLedger

**A deliberately vulnerable demo wallet — the live range for [ExactChange](https://github.com/theGoodB0rg/exactchange).**

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

LeakyLedger is a small but real fintech app — register, hold a balance, send
money, read transactions, an admin panel — built in Go with a set of
**deliberate, documented security flaws** across web, API and mobile. It exists
to be attacked: a hands-on target for pentest practice and the live system
ExactChange breaks over the wire.

> ⚠️ **Intentionally vulnerable. A security lab.** No real money or data. Run it
> only where you intend it to be attacked, and never reuse its code.

## The flaws (on purpose)

Each one is real, exploitable over HTTP, and fixed in the `-hardened` build.

| # | Flaw | Where | Fix (in `-hardened`) |
|---|---|---|---|
| 1 | **Non-idempotent webhook** → double credit | `POST /webhook` | credit once per reference, atomically |
| 2 | **IDOR / BOLA** → read anyone's transaction | `GET /api/transactions/{id}` | check ownership |
| 3 | **Mass assignment** → self-grant admin + balance | `POST /api/register` | ignore privileged fields |
| 4 | **Error-based SQL injection** | `GET /api/search?ref=` | parameterised queries |
| 5 | **Verbose error disclosure** | everywhere | generic errors, detail server-side |
| 6 | **JWT `alg:none` accepted** → forge admin | `GET /api/admin/users` | reject unsigned; trust the DB, not the token |

Full exploit + fix for each in **[docs/VULNERABILITIES.md](docs/VULNERABILITIES.md)**.

## Run it

```bash
go run ./cmd/leakyledger            # VULNERABLE build on http://127.0.0.1:9090
go run ./cmd/leakyledger -hardened  # the same app, every flaw patched
```

Demo login: `you@leakyledger.lab` / `password`. A seeded `victim@leakyledger.lab`
holds ₦2,500,000 — the obvious target for the IDOR / privilege-escalation demos.

The money path speaks the exact webhook shape ExactChange signs, so the tool runs
against it unchanged to demonstrate the double-credit.

## Android client

[`android/`](android/README.md) is a real Jetpack Compose client of this API
(log in, wallet, send, transactions) with its own deliberate mobile holes —
hardcoded config + embedded key, no certificate pinning + cleartext allowed, a
token stored in plaintext. The payoff chain: intercept the app's traffic, lift
the token, and the server's IDOR hands you the victim's balance from the phone.

## Analytics (first-party, privacy-respecting)

A built-in visitor counter — no third-party trackers. It shows page views,
unique visitors, humans vs bots, **new vs returning across days**, countries,
top pages and recent timestamps at `/stats` (token-gated).

- No cookies beyond one **random first-party id** that carries no personal data.
- **No IP addresses or user-agents are stored** (an IP+UA is one-way hashed only
  as a fallback id for no-JS clients and bots).
- Country comes from the host's geo header, not the IP.
- **Do Not Track / Global Privacy Control are honoured**, there's an
  [opt-out](/analytics/optout), and events are pruned after 180 days.

## Secrets & config

Everything is environment-driven; **no secrets live in committed config**.

| Env | Meaning | Deploy |
|---|---|---|
| `JWT_SECRET` | API token secret (weak default is a *lab* flaw) | set a real one |
| `WEBHOOK_SECRET` | webhook HMAC secret | set a real one |
| `STATS_TOKEN` | required to view `/stats` remotely (no default) | **set via a host secret** |
| `ADDR` `DB` `ANALYTICS_DB` `RATE_PER_MIN` `RESET_MINUTES` `HARDENED` | operational | as needed |

The server warns at startup if it's exposed publicly with the dev secrets. On
Fly: `fly secrets set JWT_SECRET=… WEBHOOK_SECRET=… STATS_TOKEN=…`.

## Deploy as a contained lab

Ships a static, CGO-free `Dockerfile` (+ `fly.toml`). The public lab build is
hardened *for exposure*, not for the app's logic: rate-limited per IP, data
**re-seeded hourly** so abuse rolls back, in-memory DB (nothing on disk to
corrupt), no outbound network, and a clear lab banner on every page.

```bash
fly launch --copy-config && fly deploy      # then: fly secrets set STATS_TOKEN=…
```

## Build

```bash
go test ./...   ·   go vet ./...   ·   go build ./...
```

## Layout

```
cmd/leakyledger       entrypoint + flags
internal/store        SQLite data layer (safe + deliberately-unsafe variants)
internal/auth         passwords (weak by design) + hand-rolled JWT (alg:none)
internal/server       web pages + JSON API; every VULN: marked in code
internal/analytics    first-party privacy-respecting visitor counter
web/                  embedded templates + static assets
```
