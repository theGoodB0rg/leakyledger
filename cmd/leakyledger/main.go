// Command leakyledger runs the LeakyLedger demo wallet — a deliberately
// vulnerable fintech app for security training and portfolio demos.
//
//	leakyledger                 # vulnerable build on http://127.0.0.1:9090
//	leakyledger -hardened       # the same app with every flaw fixed
//
// It is a LAB. Run it only where you intend it to be attacked.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/analytics"
	"github.com/theGoodB0rg/leakyledger/internal/geo"
	"github.com/theGoodB0rg/leakyledger/internal/server"
	"github.com/theGoodB0rg/leakyledger/internal/store"
)

func main() {
	addr := flag.String("addr", envOr("ADDR", "127.0.0.1:9090"), "address to listen on")
	dbPath := flag.String("db", envOr("DB", "leakyledger.db"), "SQLite file (\":memory:\" for ephemeral)")
	hardened := flag.Bool("hardened", os.Getenv("HARDENED") == "1", "run the patched build (all vulns fixed)")
	jwtSecret := flag.String("jwt-secret", envOr("JWT_SECRET", "dev-secret-change-me"), "JWT signing secret")
	webhookSecret := flag.String("webhook-secret", envOr("WEBHOOK_SECRET", "test-secret"), "webhook HMAC secret")
	ratePerMin := flag.Int("rate", envInt("RATE_PER_MIN", 0), "max requests/min per client IP (0 = off); use when exposed")
	resetMinutes := flag.Int("reset-minutes", envInt("RESET_MINUTES", 0), "wipe & re-seed lab data every N minutes (0 = never)")
	analyticsDB := flag.String("analytics-db", envOr("ANALYTICS_DB", "analytics.db"), "SQLite file for analytics (\":memory:\" to disable persistence)")
	statsToken := flag.String("stats-token", os.Getenv("STATS_TOKEN"), "token required to view /stats when exposed (set via a secret, never hardcoded)")
	geoDB := flag.String("geo-db", envOr("GEO_DB", "geo/dbip-country-lite.mmdb"), "offline IP->country mmdb (optional; falls back to host geo header)")
	flag.Parse()

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	an, err := analytics.Open(*analyticsDB)
	if err != nil {
		log.Printf("analytics at %q failed (%v); falling back to in-memory", *analyticsDB, err)
		if an, err = analytics.Open(":memory:"); err != nil {
			log.Fatalf("open analytics: %v", err)
		}
	}
	defer an.Close()
	an.Prune(context.Background(), 180*24*time.Hour) // retention cap

	geoResolver := geo.Open(*geoDB)
	defer geoResolver.Close()

	warnOnWeakSecrets(*addr, *jwtSecret, *webhookSecret, *statsToken)

	srv, err := server.New(st, an, server.Config{
		Addr:          *addr,
		Hardened:      *hardened,
		JWTSecret:     *jwtSecret,
		WebhookSecret: *webhookSecret,
		RatePerMin:    *ratePerMin,
		StatsToken:    *statsToken,
		Geo:           geoResolver,
	})
	if err != nil {
		log.Fatalf("server: %v", err)
	}
	if err := srv.Seed(context.Background()); err != nil {
		log.Fatalf("seed: %v", err)
	}
	srv.StartAutoReset(context.Background(), time.Duration(*resetMinutes)*time.Minute)

	mode := "VULNERABLE"
	if *hardened {
		mode = "HARDENED"
	}
	log.Printf("LeakyLedger (%s) on http://%s  —  db=%s", mode, *addr, *dbPath)
	log.Printf("demo login: you@leakyledger.lab / password")

	httpSrv := &http.Server{Addr: *addr, Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// warnOnWeakSecrets nudges toward injecting real secrets when the server is
// exposed beyond loopback. Secrets must come from the host's secret store
// (e.g. `fly secrets set`), never from committed config.
func warnOnWeakSecrets(addr, jwt, webhook, statsToken string) {
	public := !strings.HasPrefix(addr, "127.0.0.1") && !strings.HasPrefix(addr, "localhost")
	if !public {
		return
	}
	if jwt == "dev-secret-change-me" {
		log.Printf("WARNING: using the default JWT secret while exposed — set JWT_SECRET via a host secret")
	}
	if webhook == "test-secret" {
		log.Printf("WARNING: using the default webhook secret while exposed — set WEBHOOK_SECRET via a host secret")
	}
	if statsToken == "" {
		log.Printf("WARNING: STATS_TOKEN is unset — /stats will refuse non-loopback requests. Set it via a host secret to view stats remotely")
	}
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
