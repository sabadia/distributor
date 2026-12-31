package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	t.Parallel()
	h, _ := New(slog.New(slog.DiscardHandler), nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct{ Status string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != "ok" {
		t.Fatalf("body = %s, err = %v", rec.Body, err)
	}
}

func TestAccessLogCarriesNoRequestContent(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	h, _ := New(slog.New(slog.NewJSONHandler(&logs, nil)), nil)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health?phone=SECRETQUERY", nil)
	req.Header.Set("Authorization", "Bearer SECRETTOKEN")
	h.ServeHTTP(httptest.NewRecorder(), req)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/shops/SECRETPATH", nil))

	out := logs.String()
	if !strings.Contains(out, `"route":"/health"`) {
		t.Fatalf("no access log: %s", out)
	}
	if strings.Contains(out, "SECRET") {
		t.Fatalf("request content leaked into logs: %s", out)
	}
}

func TestOpenAPIFileIsCurrent(t *testing.T) {
	t.Parallel()
	_, api := New(slog.New(slog.DiscardHandler), nil)
	want, err := Spec(api)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("openapi.json is stale: run `make openapi`")
	}
}
