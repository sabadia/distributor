// Command server runs the API. `server openapi` prints its contract and
// `server migrate` updates the database schema.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sabadia/distributor/api/internal/config"
	"github.com/sabadia/distributor/api/internal/httpapi"
	"github.com/sabadia/distributor/api/internal/postgres"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "openapi":
		case "migrate":
			url := getenv("APP_MIGRATE_DATABASE_URL")
			if url == "" {
				return errors.New("APP_MIGRATE_DATABASE_URL is not set")
			}
			return postgres.Migrate(ctx, url)
		default:
			return fmt.Errorf("unknown command %q", args[0])
		}
		_, api := httpapi.New(slog.New(slog.DiscardHandler))
		spec, err := httpapi.Spec(api)
		if err != nil {
			return err
		}
		_, err = stdout.Write(spec)
		return err
	}

	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	handler, _ := httpapi.New(log)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("listening", "addr", cfg.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
