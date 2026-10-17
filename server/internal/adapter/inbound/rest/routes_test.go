package rest

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

type stubEvaluator struct{}

func (stubEvaluator) Evaluate(context.Context, string, map[string]any) (bool, error) {
	return true, nil
}

func TestRoutes(t *testing.T) {
	s := NewServer(port.Services{Evaluator: stubEvaluator{}}, slog.New(slog.DiscardHandler))
	tests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/healthz", ""},
		{http.MethodPost, "/evaluate", `{"rule": "Rider.age > 1"}`},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			s.echo.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
		})
	}
}
