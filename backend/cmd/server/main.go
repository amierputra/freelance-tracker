// Command server runs the freelance tracker API (and the built frontend, if present).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"syscall"
	"time"

	"github.com/amierputra/freelance-tracker/backend/internal/api"
	"github.com/amierputra/freelance-tracker/backend/internal/db"
	"github.com/amierputra/freelance-tracker/backend/internal/mail"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func run() error {
	db.LoadDotenv()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	loc, err := time.LoadLocation(env("APP_TZ", "Asia/Kuala_Lumpur"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	port := env("PORT", "8080")
	srv := &api.Server{DB: pool, Loc: loc, CookieSecure: flag("COOKIE_SECURE"), TrustProxy: flag("TRUST_PROXY"),
		AppURL: env("APP_URL", "http://localhost:"+port), Mail: mail.Log{}, MailMode: "log"}
	if host := os.Getenv("SMTP_HOST"); host != "" {
		from := os.Getenv("SMTP_FROM")
		if from == "" {
			return errors.New("SMTP_FROM is required when SMTP_HOST is set")
		}
		srv.Mail = mail.SMTP{Host: host, Port: env("SMTP_PORT", "587"), Username: os.Getenv("SMTP_USERNAME"),
			Password: os.Getenv("SMTP_PASSWORD"), From: from}
		srv.MailMode = "smtp"
	}
	slog.Info("email", "mode", srv.MailMode)
	go srv.RunReminders(ctx)
	mux := http.NewServeMux()
	mux.Handle("/api/", srv.Handler())
	if dir := env("STATIC_DIR", "../frontend/dist"); isDir(dir) {
		mux.Handle("/", spa(dir))
		slog.Info("serving frontend", "dir", dir)
	}

	hs := &http.Server{Addr: ":" + port, Handler: api.SecurityHeaders(mux, srv.CookieSecure), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 30 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute} // write is generous for PDFs and SMTP sends
	errc := make(chan error, 1)
	go func() { errc <- hs.ListenAndServe() }()
	slog.Info("listening", "addr", hs.Addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return hs.Shutdown(shutdownCtx)
}

func flag(key string) bool {
	v := os.Getenv(key)
	return v == "1" || v == "true"
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// spa serves files from dir and falls back to index.html for client-side routes.
func spa(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		if st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err != nil || st.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}
