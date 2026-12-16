package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Trevorcohen16/procuraos/backend/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := env("API_PORT", "8080")
	var pool *pgxpool.Pool

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		connectedPool, err := pgxpool.New(ctx, databaseURL)
		if err != nil {
			logger.Error("database pool initialization failed", "error", err)
			os.Exit(1)
		}
		if err := connectedPool.Ping(ctx); err != nil {
			logger.Error("database connection failed", "error", err)
			connectedPool.Close()
			os.Exit(1)
		}
		pool = connectedPool
		logger.Info("database connection established")
	} else {
		logger.Warn("DATABASE_URL is not configured; readiness checks will fail")
	}

	var authHandler http.Handler
	if pool != nil && os.Getenv("OIDC_ISSUER_URL") != "" {
		ttl, err := time.ParseDuration(env("SESSION_TTL", "24h"))
		if err != nil {
			logger.Error("invalid SESSION_TTL", "error", err)
			os.Exit(1)
		}
		cookieSecure, err := strconv.ParseBool(env("SESSION_COOKIE_SECURE", "true"))
		if err != nil {
			logger.Error("invalid SESSION_COOKIE_SECURE", "error", err)
			os.Exit(1)
		}
		authCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		service, err := auth.NewOIDC(authCtx, pool, auth.Config{
			IssuerURL:     os.Getenv("OIDC_ISSUER_URL"),
			ClientID:      os.Getenv("OIDC_CLIENT_ID"),
			ClientSecret:  os.Getenv("OIDC_CLIENT_SECRET"),
			RedirectURL:   os.Getenv("OIDC_REDIRECT_URL"),
			AppBaseURL:    os.Getenv("APP_BASE_URL"),
			SessionCookie: env("SESSION_COOKIE_NAME", "procuraos_session"),
			SessionTTL:    ttl,
			CookieSecure:  cookieSecure,
		})
		cancel()
		if err != nil {
			logger.Error("OIDC configuration failed", "error", err)
			os.Exit(1)
		}
		authHandler = service.Handler()
		logger.Info("OIDC authentication enabled")
	} else {
		logger.Warn("OIDC is disabled; configure OIDC_ISSUER_URL and client credentials to enable sign-in")
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           requestLogger(logger, newHandlerWithAuth(pool, authHandler)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting ProcuraOS API", "port", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	if pool != nil {
		pool.Close()
	}
}

// newHandler remains a small seam for health endpoint tests.
func newHandler(pool *pgxpool.Pool) http.Handler {
	return newHandlerWithAuth(pool, nil)
}

func newHandlerWithAuth(pool *pgxpool.Pool, authHandler http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"status":"alive"}`)
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		if pool == nil {
			writeJSON(w, http.StatusServiceUnavailable, `{"status":"not_ready","reason":"database_not_configured"}`)
			return
		}
		if err := pool.Ping(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, `{"status":"not_ready","reason":"database_unavailable"}`)
			return
		}
		writeJSON(w, http.StatusOK, `{"status":"ready"}`)
	})
	if authHandler != nil {
		mux.Handle("/auth/", authHandler)
	}
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
