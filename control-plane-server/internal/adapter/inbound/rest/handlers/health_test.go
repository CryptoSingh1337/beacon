package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubHealth struct {
	err error
}

func (s stubHealth) Check(context.Context) error {
	return s.err
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"database answers", nil, http.StatusOK, `"OK"`},
		{"database unreachable", domain.ErrDatabaseUnreachable, http.StatusServiceUnavailable, `{"error":{"message":"the database is unreachable"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.HTTPErrorHandler = ErrorHandler
			e.GET("/healthz", NewHealthHandler(stubHealth{err: tt.err}).Check)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.body) {
				t.Fatalf("GET /healthz = %d %s, want %d with %s", rec.Code, rec.Body.String(), tt.status, tt.body)
			}
		})
	}
}
