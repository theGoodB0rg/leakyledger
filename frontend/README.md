# LeakyLedger site

The Next.js front end of the [LeakyLedger](../README.md) lab: a prerendered
landing page and the sandbox web app under `/t/{sandbox}`.

```bash
npm install
npm run dev          # http://localhost:3000, expects the API on http://localhost:9090
```

Start the API with CORS open for the dev server:
`go run ./cmd/leakyledger -allow-origin http://localhost:3000` (from the repo root).

`NEXT_PUBLIC_API_BASE` chooses the API: unset for local dev, `same-origin` for
production (the Go server serves this site and the API from one origin), or a
full URL. `NEXT_PUBLIC_SITE_URL` sets the canonical address used in the sitemap
and link previews.

```
app/page.tsx              landing page
app/t/[tenant]/           the sandbox app: wallet, transactions, send, rewards,
                          support, profile, challenges, leaderboard
app/opengraph-image.tsx   link preview card
app/robots.ts, sitemap.ts crawler rules
components/Sandbox.tsx    session, board state, solve toasts
components/Shell.tsx      navigation, score bar, mode switch
lib/api.ts                typed API client
```

The production build is a standalone server (`output: "standalone"`) that the Go
binary starts and proxies to; see the root [Dockerfile](../Dockerfile).
