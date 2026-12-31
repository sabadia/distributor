// Command server runs the API.
//
//	server                     serve (APP_DATABASE_URL, APP_TOKEN_SECRET, APP_CORS_ORIGINS, APP_TRUST_PROXY)
//	server openapi             print the contract
//	server migrate             update the schema (APP_MIGRATE_DATABASE_URL)
//	server create-tenant NAME OWNER PHONE
//	                           add a tenant; the owner's password is read from stdin
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // tenants choose a time zone

	"github.com/sabadia/distributor/api/internal/auth"
	"github.com/sabadia/distributor/api/internal/books"
	"github.com/sabadia/distributor/api/internal/catalog"
	"github.com/sabadia/distributor/api/internal/config"
	"github.com/sabadia/distributor/api/internal/httpapi"
	"github.com/sabadia/distributor/api/internal/postgres"
	"github.com/sabadia/distributor/api/internal/pricing"
	"github.com/sabadia/distributor/api/internal/settings"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdin, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout io.Writer) error {
	if len(args) > 0 {
		return command(ctx, args, getenv, stdin, stdout)
	}

	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	if cfg.DatabaseURL == "" {
		return errors.New("APP_DATABASE_URL is not set")
	}
	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	svc, err := auth.NewService(postgres.NewAuthStore(pool), auth.DefaultOptions([]byte(cfg.TokenSecret)))
	if err != nil {
		return fmt.Errorf("APP_TOKEN_SECRET: %w", err)
	}
	handler, _ := httpapi.New(log, svc, httpapi.TrustProxy(cfg.TrustProxy),
		httpapi.WithAccess(postgres.NewAccessStore(pool)),
		httpapi.WithCatalog(catalog.NewService(postgres.NewCatalogStore(pool))),
		httpapi.WithSettings(settings.NewService(postgres.NewSettingsStore(pool), time.Now)),
		httpapi.WithBooks(books.NewService(postgres.NewBookStore(pool), settings.NewService(postgres.NewSettingsStore(pool), time.Now))),
		httpapi.WithPricing(pricing.NewService(postgres.NewRateStore(pool), postgres.NewCatalogStore(pool),
			settings.NewService(postgres.NewSettingsStore(pool), time.Now))))
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.CORS(cfg.CORSOrigins, handler),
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

func command(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout io.Writer) error {
	if args[0] == "openapi" {
		_, api := httpapi.New(slog.New(slog.DiscardHandler), nil)
		spec, err := httpapi.Spec(api)
		if err != nil {
			return err
		}
		_, err = stdout.Write(spec)
		return err
	}

	url := getenv("APP_MIGRATE_DATABASE_URL")
	if url == "" {
		return errors.New("APP_MIGRATE_DATABASE_URL is not set")
	}
	switch {
	case args[0] == "migrate" && len(args) == 1:
		return postgres.Migrate(ctx, url)
	case args[0] == "create-tenant" && len(args) == 4:
		// Read from stdin so the password never shows in the process list or shell history.
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read password: %w", err)
		}
		hash, err := auth.HashPassword(strings.TrimRight(line, "\r\n"))
		if err != nil {
			return err
		}
		return postgres.CreateTenant(ctx, url, postgres.NewTenant{
			Name: args[1], OwnerName: args[2], PasswordHash: hash,
			Phone: auth.NormalizePhone(args[3], auth.DefaultOptions(nil).CountryCode),
		})
	default:
		return fmt.Errorf("unknown command or wrong arguments: %q", args[0])
	}
}
