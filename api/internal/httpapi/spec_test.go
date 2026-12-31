package httpapi_test

import (
	"log/slog"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/sabadia/distributor/api/internal/httpapi"
)

// Clients are generated from the contract, so it must name the tenant header
// wherever the server demands one.
func TestEveryTenantOperationDeclaresTheHeader(t *testing.T) {
	t.Parallel()
	_, api := httpapi.New(slog.New(slog.DiscardHandler), nil)
	checked := 0
	for path, item := range api.OpenAPI().Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Delete} {
			if op == nil || !slices.Contains(op.Tags, "tenant") {
				continue
			}
			checked++
			if !slices.ContainsFunc(op.Parameters, func(p *huma.Param) bool {
				return p.Name == "X-Tenant-ID" && p.In == "header" && p.Required
			}) {
				t.Errorf("%s %s does not declare X-Tenant-ID", op.Method, path)
			}
		}
	}
	if checked < 20 {
		t.Fatalf("only %d tenant operations found", checked)
	}
}
