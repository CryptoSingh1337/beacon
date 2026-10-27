package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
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

func signedIn(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("user", domain.User{Id: 1, Name: "Alice", Email: "alice@example.com"})
		return next(c)
	}
}

func inProject(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("project", domain.Project{Id: 5, Key: "checkout", Name: "Checkout"})
		return next(c)
	}
}

func inOrganization(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("organization", domain.Organization{Id: 4, Key: "acme", Name: "Acme"})
		return next(c)
	}
}

func inEnvironment(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("environment", domain.Environment{Id: 4, ProjectId: 5, Key: "production", Name: "Production"})
		return next(c)
	}
}

func jsonRequest(method string, path string, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return req
}
