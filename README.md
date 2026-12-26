# LeakyLedger

**A wallet app that is meant to be broken: a scored hacking range you play on the web and on Android.**

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![CI](https://github.com/theGoodB0rg/leakyledger/actions/workflows/ci.yml/badge.svg)](https://github.com/theGoodB0rg/leakyledger/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Play it now: <https://leakyledger-lab.fly.dev>** · [Android app (APK)](https://github.com/theGoodB0rg/leakyledger/releases/latest)

LeakyLedger looks and behaves like a small fintech product: you hold a balance,
send money, read receipts, chat with support, redeem a promo code. Underneath it
carries twelve deliberate security flaws. Every visitor gets a private sandbox
with its own accounts and money, the server detects each exploit the moment it
lands, and a leaderboard ranks everyone who has played.

It is a Go API, a Next.js site and a native Android app, served from one URL.

> **A security lab, vulnerable on purpose.** No real money, no real data. Run it
> only where you intend it to be attacked, and never reuse its code.

## How to play

1. Open the [live lab](https://leakyledger-lab.fly.dev) and press **Spin up your
   sandbox**. You are signed in as `you@leakyledger.lab` with ₦500.
2. Use the app. Open **Challenges** to see the twelve objectives. In **guided**
   mode each one has a brief and hints; **realistic** mode gives you nothing.
3. Break something. The score bar moves as soon as the exploit works; there is
   nothing to submit, except for the two flag challenges.
4. On Android, install the [APK](https://github.com/theGoodB0rg/leakyledger/releases/latest),
   choose **I already have a sandbox code** and enter the code from your sandbox
   address (`/t/CODE`). Score and money are shared between the two.

Your sandbox is yours alone: nothing you do affects another player, and you can
reset it at any time.

## The challenges

| Challenge | Class | Where | Points |
|---|---|---|---|
| Peeping Tom | Broken access control (IDOR) | receipts | 20 |
| Inside Job | Server-side request forgery | profile picture | 35 |
| Quote Unquote | SQL injection | transaction search | 20 |
| Persistent Pest | Stored XSS | support chat | 30 |
| Too Much Information | Information disclosure | error responses | 15 |
| Field Promotion | Mass assignment | registration | 25 |
| Daylight Robbery | Non-idempotent webhook (double credit) | top-up webhook | 30 |
| Double Dip | Business logic (promo reuse) | rewards | 25 |
| Skeleton Key | JWT `alg: none` accepted | any authenticated call | 30 |
| Crown Jewels | Privilege escalation, capture the flag | admin API | 40 |
| Baked In | Hard-coded secret in the APK, capture the flag | Android app | 30 |
| Link and Run | Exported deep link moves money | Android app | 30 |

Worked exploits and the fix for every one are in
[docs/VULNERABILITIES.md](docs/VULNERABILITIES.md) (spoilers).

## How it is built

```
            one origin (https://leakyledger-lab.fly.dev)
                              |
                    +---------+----------+
                    |   Go server        |   net/http, no framework
                    |   /api/...         |   platform: new sandbox, catalog, analytics
                    |   /t/{id}/api/...  |   the vulnerable wallet API, per sandbox
                    |   everything else -+--> Next.js site (landing page, sandbox app)
                    +---------+----------+
                              |
                      SQLite (pure Go)        Android app (Jetpack Compose)
                                              talks to the same /t/{id}/api
```

- **Sandboxes.** Every table carries a sandbox id and every query filters on it.
  A sandbox is created and seeded on first use (a demo user, a wealthy victim, an
  admin holding a flag) and deleted once it has sat idle (two weeks on the public lab).
- **Scoring.** The handlers that contain a flaw also recognise it being used: a
  receipt read by someone who does not own it, a search that broke the query, a
  webhook reference seen twice, a token with `alg: none`. Flags are derived per
  sandbox with HMAC, so a flag leaked from one sandbox is worthless in another.
- **One URL.** The Go server is the only public listener. It answers the API and
  reverse-proxies every other path to the Next.js server it runs beside itself,
  so there is no CORS, analytics stay first-party, and there is one link to share.
- **Site.** Next.js with a statically prerendered landing page (titles, link
  preview card, sitemap, robots) and a client-rendered sandbox app.
- **Android.** A Compose app with its own navigation, animations and solve
  celebrations. See [android/README.md](android/README.md).

## Safe to host

The flaws are real but contained:

- No code execution path. The SSRF challenge is **simulated**: the server never
  makes the outbound request, it only recognises an internal target and shows
  what such a fetch would have exposed.
- Per-sandbox isolation, per-IP rate limiting, idle sandboxes pruned.
- All data is fictional and created by the server. Nothing is collected from
  players beyond an optional leaderboard handle.
- `-hardened` runs the same app with every flaw fixed, which is also how the
  fixes are documented and tested.

## Run it locally

```bash
# API only, vulnerable build, http://127.0.0.1:9090
go run ./cmd/leakyledger
go run ./cmd/leakyledger -hardened        # every flaw patched

# the site, in a second terminal (talks to the API on :9090)
go run ./cmd/leakyledger -allow-origin http://localhost:3000
cd frontend && npm install && npm run dev  # http://localhost:3000

# the Android app against your machine
cd android && ./gradlew :app:assembleDebug -PapiBase=http://10.0.2.2:9090
```

To run everything on one port, as production does, build the site and let the Go
server run it:

```bash
cd frontend && NEXT_PUBLIC_API_BASE=same-origin npm run build && cp -r .next/static .next/standalone/.next/ && cd ..
PORT=3000 HOSTNAME=127.0.0.1 go run ./cmd/leakyledger \
  -web-upstream http://127.0.0.1:3000 -web-cmd "node frontend/.next/standalone/server.js"
```

## Tests

```bash
go test ./...     # includes an end-to-end run that solves all twelve challenges
go vet ./...
```

CI runs the Go tests, type-checks and builds the site, then starts the server
and proves over HTTP that the exploits land and score on the vulnerable build
and are refused by `-hardened`.

## Analytics (first-party, privacy-respecting)

A built-in visit counter, no third-party scripts. `/stats` (token-gated) shows
page views, unique visitors, humans and bots, new and returning visitors across
days, countries and top pages, plus Android app sessions.

- One random first-party id (a cookie on the web, a random install id in the
  app). It carries no personal data and is not derived from the device.
- No IP addresses or user agents are stored. An IP and user agent are hashed one
  way only as a fallback id for clients without cookies.
- Country comes from the host's geo header or an offline IP lookup; the IP is not kept.
- Do Not Track and Global Privacy Control are honoured. Events are pruned after 180 days.

## Configuration

Everything is set through the environment. No secret lives in a committed file.

| Variable | Meaning |
|---|---|
| `JWT_SECRET` | signs API tokens (set a real one when hosting) |
| `GAME_SECRET` | derives each sandbox's flags (set a real one, keep it stable) |
| `STATS_TOKEN` | required to view `/stats` remotely; no default |
| `WEBHOOK_SECRET` | webhook HMAC key. Public on purpose: players need it for the double-credit challenge |
| `APP_KEY` | the key shipped inside the APK. Public on purpose: finding it is a challenge |
| `ADDR` `DB` `ANALYTICS_DB` `GEO_DB` | listen address and file locations |
| `RATE_PER_MIN` `PRUNE_HOURS` `HARDENED` | rate limit per IP, idle sandbox lifetime, patched build |
| `WEB_UPSTREAM` `WEB_CMD` | the site to serve beside the API, and the command that runs it |
| `ALLOW_ORIGIN` | CORS origin, only needed when the site runs on another origin (local dev) |

## Deploy

One container holds the Go server and the built site ([Dockerfile](Dockerfile),
[fly.toml](fly.toml)).

```bash
fly secrets set JWT_SECRET=... GAME_SECRET=... STATS_TOKEN=...
fly deploy
```

The Android APK is built, signed and attached to a GitHub release by
[a workflow](.github/workflows/android-release.yml) whenever `android/` changes
on `main`. The signing key comes from repository secrets, so every release can
update an installed copy.

## Layout

```
cmd/leakyledger       entrypoint, flags, runs the site beside the API
internal/server       HTTP API; every flaw is marked VULN: next to its fix
internal/game         challenge catalog, per-sandbox flags, scoring, leaderboard
internal/store        SQLite data layer (safe and deliberately unsafe variants)
internal/auth         passwords and a hand-rolled JWT (the alg:none flaw lives here)
internal/analytics    first-party visit counter
internal/geo          offline IP-to-country lookup
frontend/             Next.js site and sandbox web app
android/              Jetpack Compose client
docs/                 exploit write-ups and fixes
```

## Related

[ExactChange](https://github.com/theGoodB0rg/exactchange) is a payment-webhook
resilience tester. LeakyLedger's top-up webhook speaks the shape it signs, so it
doubles as a live target for the double-credit class.
