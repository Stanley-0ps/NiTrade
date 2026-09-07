// NiTrade API entrypoint.
//
// Wire-up order: configuration → logging → database → cache → HTTP server.
// The process blocks until SIGINT/SIGTERM, then drains in-flight requests and
// closes all dependencies before exiting cleanly.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	"github.com/yourusername/nitrade/internal/cache"
	"github.com/yourusername/nitrade/internal/config"
	"github.com/yourusername/nitrade/internal/database"
	"github.com/yourusername/nitrade/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to an optional YAML config file")
	flag.Parse()

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	log, err := logger.New(logger.Config{
		Level:   cfg.Logger.Level,
		Format:  cfg.Logger.Format,
		NoColor: cfg.Logger.NoColor,
	})
	if err != nil {
		return err
	}

	log.Info().
		Str("app", cfg.App.Name).
		Str("environment", cfg.App.Environment).
		Str("version", cfg.App.Version).
		Msg("starting NiTrade API")
	defer log.Info().Msg("NiTrade API stopped")

	// --- Database -------------------------------------------------------------
	_, sqlDB, err := database.New(cfg.Database, log)
	if err != nil {
		return err
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close database pool")
		}
	}()

	// --- Redis cache ----------------------------------------------------------
	rdb, err := cache.New(cfg.Redis, log)
	if err != nil {
		return err
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close redis client")
		}
	}()

	// --- HTTP server ----------------------------------------------------------
	srv := newServer(cfg, log, sqlDB, rdb)

	errCh := make(chan error, 1)
	go func() {
		log.Info().Int("port", cfg.Server.Port).Msg("HTTP server listening")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http server: %w", err)
		}
	}()

	// Block until a signal arrives or the server dies on its own.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info().Msg("shutdown signal received; draining connections")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info().Msg("http server shut down cleanly")

	return nil
}

// newServer registers the routes and returns a tuned *http.Server. Routes use
// Go 1.22 method+pattern ServeMux syntax.
func newServer(cfg *config.Config, log zerolog.Logger, sqlDB *sql.DB, rdb *redis.Client) *http.Server {
	health := &healthAPI{
		app:   cfg.App.Name,
		env:   cfg.App.Environment,
		ver:   cfg.App.Version,
		log:   log,
		sqlDB: sqlDB,
		rdb:   rdb,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", health.root)
	mux.HandleFunc("GET /health/live", health.live)
	mux.HandleFunc("GET /health/ready", health.ready)

	return &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           mux,
		ReadTimeout:       cfg.Server.ReadTimeout,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
		// Server-internal errors flow into structured logs instead of the
		// default log package.
		ErrorLog: stdlog.New(serverErrorWriter{log: log}, "", 0),
	}
}

// serverErrorWriter adapts http.Server's error stream to Zerolog.
type serverErrorWriter struct{ log zerolog.Logger }

func (w serverErrorWriter) Write(p []byte) (int, error) {
	w.log.Error().Msg(strings.TrimSpace(string(p)))
	return len(p), nil
}

type healthAPI struct {
	app   string
	env   string
	ver   string
	log   zerolog.Logger
	sqlDB *sql.DB
	rdb   *redis.Client
}

func (h *healthAPI) root(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"service":     h.app,
		"environment": h.env,
		"version":     h.ver,
		"status":      "running",
	})
}

func (h *healthAPI) live(w http.ResponseWriter, _ *http.Request) {
	// Liveness: the process is up. No dependency checks.
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *healthAPI) ready(w http.ResponseWriter, _ *http.Request) {
	// Readiness: are all required dependencies reachable? Return 503 until
	// they are so orchestrators can stop routing traffic here.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	checks := make(map[string]string, 2)
	healthy := true

	if err := h.sqlDB.PingContext(ctx); err != nil {
		checks["database"] = "unreachable"
		healthy = false
		h.log.Error().Err(err).Msg("readiness: database unreachable")
	} else {
		checks["database"] = "ok"
	}

	if err := h.rdb.Ping(ctx).Err(); err != nil {
		checks["redis"] = "unreachable"
		healthy = false
		h.log.Error().Err(err).Msg("readiness: redis unreachable")
	} else {
		checks["redis"] = "ok"
	}

	status := http.StatusOK
	state := "ready"
	if !healthy {
		status = http.StatusServiceUnavailable
		state = "unavailable"
	}
	writeJSON(w, status, map[string]any{"status": state, "checks": checks})
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		// Header already sent; nothing left but to log.
		fmt.Fprintf(os.Stderr, "writeJSON: encode: %v\n", err)
	}
}
