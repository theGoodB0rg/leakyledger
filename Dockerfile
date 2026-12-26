# --- geo database (DB-IP Country Lite, CC BY 4.0; fetched, not committed) ---
FROM alpine:3 AS geo
RUN apk add --no-cache curl
RUN M=$(date +%Y-%m); \
    curl -fsSL "https://download.db-ip.com/free/dbip-country-lite-$M.mmdb.gz" -o g.gz \
    || curl -fsSL "https://download.db-ip.com/free/dbip-country-lite-2026-12.mmdb.gz" -o g.gz; \
    gunzip -c g.gz > /geo.mmdb

# --- build ---
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Pure-Go (no cgo) static binary — the SQLite driver is modernc, so this works.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/leakyledger ./cmd/leakyledger

# --- run ---
# Root (not :nonroot) so the process can write the mounted Fly volume at /data
# where analytics persists. Acceptable for an isolated lab with no RCE path.
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build /out/leakyledger /app/leakyledger
COPY --from=geo /geo.mmdb /app/geo/dbip-country-lite.mmdb

# Contained-lab defaults: listen on all interfaces, in-memory DB (nothing to
# persist or corrupt on disk), rate-limited, data re-seeded hourly. The lab is
# intentionally the VULNERABLE build; run with HARDENED=1 to serve the fix.
ENV ADDR=0.0.0.0:8080 \
    DB=:memory: \
    ANALYTICS_DB=:memory: \
    GEO_DB=/app/geo/dbip-country-lite.mmdb \
    RATE_PER_MIN=120 \
    RESET_MINUTES=60 \
    HARDENED=0

EXPOSE 8080
ENTRYPOINT ["/app/leakyledger"]
