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
		{"streamed far over the limit", 4 * maxRequestBodyBytes, false, "1.0", http.StatusBadRequest},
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
			if !tt.contentLength {
				req.ContentLength = -1
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}
