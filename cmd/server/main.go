package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mangastream/internal/auth"
	"mangastream/internal/config"
	"mangastream/internal/render"
	mockstore "mangastream/internal/store/mock"
	"mangastream/internal/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	slog.Info("starting MangaStream", "env", cfg.Env, "addr", cfg.Addr(), "db", cfg.DatabaseURL != "")

	// ── Stores (mock until DATABASE_URL is set) ───────────────────────────────
	mangaStore := mockstore.NewMangaStore()
	userStore := mockstore.NewUserStore()
	sessionStore := mockstore.NewSessionStore()

	// ── Auth ─────────────────────────────────────────────────────────────────
	sessions := auth.NewSessionService(sessionStore, cfg.SessionDuration, cfg.IsProduction())

	// Purge expired sessions every 6 hours in the background.
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			n, err := sessionStore.DeleteExpired(context.Background())
			if err != nil {
				slog.Error("purge sessions", "err", err)
			} else if n > 0 {
				slog.Info("purged expired sessions", "count", n)
			}
		}
	}()

	// ── Templates ────────────────────────────────────────────────────────────
	renderer, err := render.New(web.FS, map[string]string{
		"home.html":   "templates/home.html",
		"manga.html":  "templates/manga.html",
		"reader.html": "templates/reader.html",
	})
	if err != nil {
		slog.Error("parse templates", "err", err)
		os.Exit(1)
	}

	// ── HTTP server ───────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      web.NewRouter(renderer, mangaStore, userStore, sessions),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("server listening", "addr", cfg.Addr())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
	slog.Info("server stopped")
}
