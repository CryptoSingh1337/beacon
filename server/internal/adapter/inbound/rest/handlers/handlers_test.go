package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

type result[T any] struct {
	Data  T `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func serve[T any](t *testing.T, e *echo.Echo, req *http.Request) (int, string, result[T]) {
	t.Helper()
	e.HTTPErrorHandler = ErrorHandler
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var res result[T]
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decoding response %q: %v", rec.Body.String(), err)
	}
	return rec.Code, rec.Body.String(), res
}
