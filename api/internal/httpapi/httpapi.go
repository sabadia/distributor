// Package httpapi is the inbound HTTP adapter. It owns routing and the OpenAPI contract.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/sabadia/distributor/api/internal/access"
	"github.com/sabadia/distributor/api/internal/auth"
	"github.com/sabadia/distributor/api/internal/books"
	"github.com/sabadia/distributor/api/internal/catalog"
	"github.com/sabadia/distributor/api/internal/pricing"
	"github.com/sabadia/distributor/api/internal/settings"
)

// Version is the API contract version.
const Version = "0.1.0"

type options struct {
	trustProxy bool
	access     access.Store
	settings   *settings.Service
	catalog    *catalog.Service
	pricing    *pricing.Service
	books      *books.Service
}

// Option changes how the handler behaves.
type Option func(*options)

// TrustProxy takes the caller's address from X-Forwarded-For. Use it only when
// every request arrives through a reverse proxy that appends that header.
func TrustProxy(trust bool) Option { return func(s *options) { s.trustProxy = trust } }

// WithAccess sets where tenant roles are read from.
func WithAccess(store access.Store) Option { return func(s *options) { s.access = store } }

// WithSettings sets the service behind the business rule operations.
func WithSettings(svc *settings.Service) Option { return func(s *options) { s.settings = svc } }

// WithCatalog sets the service behind the product master operations.
func WithCatalog(svc *catalog.Service) Option { return func(s *options) { s.catalog = svc } }

// WithPricing sets the service behind the price operations.
func WithPricing(svc *pricing.Service) Option { return func(s *options) { s.pricing = svc } }

// WithBooks sets the service behind the ledger operations.
func WithBooks(svc *books.Service) Option { return func(s *options) { s.books = svc } }

// New returns the HTTP handler and the API it serves.
// svc may be nil when only the contract is needed.
func New(log *slog.Logger, svc *auth.Service, opts ...Option) (http.Handler, huma.API) {
	var set options
	for _, opt := range opts {
		opt(&set)
	}
	router := chi.NewMux()
	router.Use(middleware.RequestID, accessLog(log), middleware.Recoverer, clientAddress(set.trustProxy))
	config := huma.DefaultConfig("Distributor API", Version)
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		bearer: {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}
	api := humachi.New(router, config)
	registerHealth(api)
	registerAuth(api, svc, log)
	g := guard{api: api, auth: svc, store: set.access, log: log}
	registerTenant(g)
	registerSettings(g, set.settings, set.catalog)
	registerPricing(g, set.pricing)
	registerSchemes(g, set.pricing)
	registerBooks(g, set.books)
	registerCatalog(g, set.catalog)
	registerPlaces(g, set.catalog)
	return router, api
}

type healthOutput struct {
	Body struct {
		Status string `json:"status" enum:"ok" doc:"Service status"`
	}
}

func registerHealth(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "Liveness check",
		Tags:        []string{"system"},
	}, func(context.Context, *struct{}) (*healthOutput, error) {
		out := &healthOutput{}
		out.Body.Status = "ok"
		return out, nil
	})
}

// accessLog records request metadata only: never bodies, queries or headers.
func accessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			// The route pattern, not the path, so identifiers stay out of logs.
			log.LogAttrs(r.Context(), slog.LevelInfo, "request",
				slog.String("request_id", middleware.GetReqID(r.Context())),
				slog.String("method", r.Method),
				slog.String("route", chi.RouteContext(r.Context()).RoutePattern()),
				slog.Int("status", ww.Status()),
				slog.Duration("duration", time.Since(start)),
			)
		})
	}
}
