package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/config"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

func TestNewServer_AnswersCORSForConfiguredOriginsOnly(t *testing.T) {
	tests := []struct {
		name    string
		allowed []string
		origin  string
		want    string
	}{
		{"allowed origin", []string{"https://app.example.com"}, "https://app.example.com", "https://app.example.com"},
		{"other origin", []string{"https://app.example.com"}, "https://evil.example.com", ""},
		{"no origins configured", nil, "https://app.example.com", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Api.WhitelistedPath = []string{"/healthz"}
			cfg.Api.Cors.AllowedOrigins = tt.allowed
			e := NewServer(cfg, port.Services{}, slog.New(slog.DiscardHandler))

			req := httptest.NewRequest(http.MethodOptions, "/healthz", nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.want {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewServer_LimitsRequestBodies(t *testing.T) {
	cfg := &config.Config{}
	cfg.Api.VersionHeader = "X-API-Version"
	cfg.Api.WhitelistedPath = []string{"/evaluate"}
	e := NewServer(cfg, port.Services{}, slog.New(slog.DiscardHandler))

	tests := []struct {
		name          string
		size          int
		contentLength bool
		version       string
		want          int
	}{
		{"under the limit", maxRequestBodyBytes, true, "", http.StatusBadRequest},
		{"declared over the limit", maxRequestBodyBytes + 1, true, "1.0", http.StatusRequestEntityTooLarge},
		{"streamed over the limit", maxRequestBodyBytes + 1, false, "1.0", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := `{"rule": "` + strings.Repeat("a", tt.size-len(`{"rule": ""}`)) + `"}`
			var body io.Reader = strings.NewReader(rule)
			if !tt.contentLength {
				body = io.MultiReader(body)
			}
			req := httptest.NewRequest(http.MethodPost, "/evaluate", body)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-API-Version", tt.version)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestNewServer_McpNeedsACredential(t *testing.T) {
	cfg := &config.Config{}
	cfg.Api.PublicUrl = "https://api.beacon.dev"
	cfg.Api.VersionHeader = "X-API-Version"
	cfg.Api.WhitelistedPath = []string{"/healthz"}
	e := NewServer(cfg, port.Services{}, slog.New(slog.DiscardHandler))

	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
	want := `Bearer resource_metadata="https://api.beacon.dev/.well-known/oauth-protected-resource/mcp"`
	if got := rec.Header().Get("WWW-Authenticate"); got != want {
		t.Fatalf("WWW-Authenticate = %q, want %q", got, want)
	}
}

func TestNewServer_OAuthMetadataIsPublic(t *testing.T) {
	cfg := &config.Config{}
	cfg.Api.PublicUrl = "https://api.beacon.dev"
	cfg.Api.OAuth.AuthorizeUrl = "https://app.beacon.dev/oauth/authorize"
	cfg.Api.WhitelistedPath = []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp",
		"/.well-known/oauth-authorization-server"}
	e := NewServer(cfg, port.Services{}, slog.New(slog.DiscardHandler))

	for _, path := range []string{
		"/.well-known/oauth-protected-resource",
		"/.well-known/oauth-protected-resource/mcp",
		"/.well-known/oauth-authorization-server",
	} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"https://api.beacon.dev`) {
				t.Fatalf("GET %s = %d %s, want the metadata without a credential", path, rec.Code, rec.Body.String())
			}
		})
	}
}
