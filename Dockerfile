# One image, one URL: the Go server answers the API and hands every other path
# to the Next.js site it runs beside itself.

# --- geo database (DB-IP Country Lite, CC BY 4.0; fetched, not committed) ---
FROM alpine:3 AS geo
RUN apk add --no-cache curl
RUN M=$(date +%Y-%m); \
    curl -fsSL "https://download.db-ip.com/free/dbip-country-lite-$M.mmdb.gz" -o g.gz \
    || curl -fsSL "https://download.db-ip.com/free/dbip-country-lite-2026-12.mmdb.gz" -o g.gz; \
    gunzip -c g.gz > /geo.mmdb

# --- API (Go) ---
FROM golang:1.26 AS api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
# Pure-Go (no cgo) static binary — the SQLite driver is modernc, so this works.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/leakyledger ./cmd/leakyledger

# --- site (Next.js, standalone output) ---
FROM node:22-alpine AS site
WORKDIR /site
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
# The browser calls the API on the origin that served the page.
ENV NEXT_PUBLIC_API_BASE=same-origin \
    NEXT_TELEMETRY_DISABLED=1
RUN npm run build && mkdir -p public

# --- run ---
# Root (not a dedicated user) so the process can write the mounted Fly volume at
# /data. Acceptable for an isolated lab with no code-execution path.
FROM node:22-alpine
WORKDIR /app
COPY --from=api /out/leakyledger /app/leakyledger
COPY --from=geo /geo.mmdb /app/geo/dbip-country-lite.mmdb
COPY --from=site /site/.next/standalone /app/site
COPY --from=site /site/.next/static /app/site/.next/static
COPY --from=site /site/public /app/site/public

# Contained-lab defaults: rate-limited, throwaway data, the VULNERABLE build
# (run with HARDENED=1 to serve the fix). The site listens on loopback only;
# the Go server is the single public listener.
ENV ADDR=0.0.0.0:8080 \
    DB=:memory: \
    ANALYTICS_DB=:memory: \
    GEO_DB=/app/geo/dbip-country-lite.mmdb \
    RATE_PER_MIN=300 \
    HARDENED=0 \
    WEB_UPSTREAM=http://127.0.0.1:3000 \
    WEB_CMD="node --max-old-space-size=128 /app/site/server.js" \
    PORT=3000 \
    HOSTNAME=127.0.0.1 \
    NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1

EXPOSE 8080
ENTRYPOINT ["/app/leakyledger"]
