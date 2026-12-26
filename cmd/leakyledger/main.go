// Command leakyledger runs the LeakyLedger platform — a deliberately vulnerable
// fintech app turned into a multiplayer, scored CTF. Each player gets an isolated
// sandbox under /t/{tenant}/...; challenges are detected as exploits land.
//
//	leakyledger                 # vulnerable build on http://127.0.0.1:9090
//	leakyledger -hardened       # every flaw fixed (the "solution" view)
//
// It is a LAB. Run it only where you intend it to be attacked.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/theGoodB0rg/leakyledger/internal/analytics"
	"github.com/theGoodB0rg/leakyledger/internal/game"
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
	gameSecret := flag.String("game-secret", envOr("GAME_SECRET", "dev-flag-secret-change-me"), "secret for deriving per-tenant flags")
	appKey := flag.String("app-key", envOr("APP_KEY", "ll_live_7f3ac91b2e8d4a60"), "the key baked into the Android APK (intentionally recoverable; apk-secret challenge)")
	allowOrigin := flag.String("allow-origin", envOr("ALLOW_ORIGIN", ""), "CORS origin for the SPA (e.g. http://localhost:3000)")
	ratePerMin := flag.Int("rate", envInt("RATE_PER_MIN", 0), "max requests/min per client IP (0 = off)")
	analyticsDB := flag.String("analytics-db", envOr("ANALYTICS_DB", "analytics.db"), "SQLite file for analytics")
	statsToken := flag.String("stats-token", os.Getenv("STATS_TOKEN"), "token to view /stats remotely")
	geoDB := flag.String("geo-db", envOr("GEO_DB", "geo/dbip-country-lite.mmdb"), "offline IP->country mmdb")
	webUpstream := flag.String("web-upstream", envOr("WEB_UPSTREAM", ""), "serve every non-API path from this web frontend (e.g. http://127.0.0.1:3000)")
	webCmd := flag.String("web-cmd", envOr("WEB_CMD", ""), "command that runs the web frontend; started and kept alive by this process")
	pruneHours := flag.Int("prune-hours", envInt("PRUNE_HOURS", 48), "delete sandboxes idle longer than N hours (0 = never)")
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
	an.Prune(context.Background(), 180*24*time.Hour)

	geoResolver := geo.Open(*geoDB)
	defer geoResolver.Close()

	gm := game.New(st, *gameSecret)

	warnOnWeakSecrets(*addr, *jwtSecret, *webhookSecret, *statsToken)

	srv, err := server.New(st, gm, an, server.Config{
		Addr:          *addr,
		Hardened:      *hardened,
		JWTSecret:     *jwtSecret,
		WebhookSecret: *webhookSecret,
		GameSecret:    *gameSecret,
		AppKey:        *appKey,
		AllowOrigin:   *allowOrigin,
		WebUpstream:   *webUpstream,
		RatePerMin:    *ratePerMin,
		StatsToken:    *statsToken,
		Geo:           geoResolver,
	})
	if err != nil {
		log.Fatalf("server: %v", err)
	}

	// Housekeeping: prune idle sandboxes so the public lab stays clean.
	if *pruneHours > 0 {
		go func() {
			keep := time.Duration(*pruneHours) * time.Hour
			t := time.NewTicker(time.Hour)
			defer t.Stop()
			for range t.C {
				st.PruneTenants(context.Background(), keep)
				an.Prune(context.Background(), 180*24*time.Hour)
			}
		}()
	}

	if *webCmd != "" {
		go superviseWeb(*webCmd)
	}

	mode := "VULNERABLE"
	if *hardened {
		mode = "HARDENED"
	}
	log.Printf("LeakyLedger (%s) on http://%s  —  POST /api/new for a sandbox", mode, *addr)
	if *webUpstream != "" {
		log.Printf("serving the web frontend from %s", *webUpstream)
	}

	httpSrv := &http.Server{Addr: *addr, Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// superviseWeb runs the web frontend as a child process and starts it again if
// it ever exits, so one container serves the site and the API together.
func superviseWeb(cmdline string) {
	parts := strings.Fields(cmdline)
	if len(parts) == 0 {
		return
	}
	for {
		cmd := exec.Command(parts[0], parts[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		started := time.Now()
		err := cmd.Run()
		log.Printf("web frontend exited (%v); restarting", err)
		if time.Since(started) < 5*time.Second {
			time.Sleep(2 * time.Second) // do not spin if it cannot start at all
		}
	}
}

func warnOnWeakSecrets(addr, jwt, webhook, statsToken string) {
	if strings.HasPrefix(addr, "127.0.0.1") || strings.HasPrefix(addr, "localhost") {
		return
	}
	if jwt == "dev-secret-change-me" {
		log.Printf("WARNING: default JWT secret while exposed — set JWT_SECRET via a host secret")
	}
	if webhook == "test-secret" {
		log.Printf("NOTE: default webhook secret (intentionally public for the lab's double-credit challenge)")
	}
	if statsToken == "" {
		log.Printf("WARNING: STATS_TOKEN unset — /stats refuses non-loopback requests")
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
