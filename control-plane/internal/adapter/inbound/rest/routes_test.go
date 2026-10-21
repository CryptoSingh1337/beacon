package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/port"
)

func TestRegisterRoutes_RateLimitsAuthRoutesPerIP(t *testing.T) {
	e := echo.New()
	RegisterRoutes(e, port.Services{}, "X-API-Version")
	post := func(path string, remoteAddr string) int {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.RemoteAddr = remoteAddr
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := range authRequestsPerMinute {
		if status := post("/sign-in", "203.0.113.7:1234"); status != http.StatusBadRequest {
			t.Fatalf("request %d status = %d, want %d", i+1, status, http.StatusBadRequest)
		}
	}
	tests := []struct {
		name       string
		path       string
		remoteAddr string
		want       int
	}{
		{"same IP past the limit", "/sign-in", "203.0.113.7:1234", http.StatusTooManyRequests},
		{"same IP on another limited route", "/forgot-password", "203.0.113.7:1234", http.StatusTooManyRequests},
		{"same IP on an unlimited route", "/refresh-token", "203.0.113.7:1234", http.StatusBadRequest},
		{"another IP", "/sign-in", "203.0.113.8:1234", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status := post(tt.path, tt.remoteAddr); status != tt.want {
				t.Fatalf("status = %d, want %d", status, tt.want)
			}
		})
	}
}
