package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubSdk struct {
	err error
}

func (s stubSdk) GetSdkTokens(context.Context, domain.GetSdkTokensQuery) (domain.SdkTokens, error) {
	return domain.SdkTokens{}, s.err
}

func (s stubSdk) GetSdkState(context.Context, domain.GetSdkStateQuery) (domain.SdkState, error) {
	return domain.SdkState{}, s.err
}

func TestSdk_DistributionDisabled(t *testing.T) {
	sdk := NewSdkHandler(stubSdk{err: domain.ErrDistributionDisabled})
	target := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("user", domain.AuthenticatedApiKey{Id: 7})
			c.Set("project", domain.Project{Key: "checkout"})
			c.Set("environment", domain.Environment{Id: 3, Key: "production"})
			return next(c)
		}
	}
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler
	e.POST("/projects/:projectKey/sdk/:environmentKey/tokens", sdk.IssueTokens, target)
	e.GET("/projects/:projectKey/sdk/:environmentKey/state", sdk.GetState, target)

	for _, method := range []string{http.MethodPost, http.MethodGet} {
		path := "/projects/checkout/sdk/production/tokens"
		if method == http.MethodGet {
			path = "/projects/checkout/sdk/production/state"
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		want := `{"error":{"message":"flag distribution is disabled"}}`
		if rec.Code != http.StatusServiceUnavailable || rec.Body.String() != want+"\n" {
			t.Fatalf("%s %s = %d %s, want 503 with %s", method, path, rec.Code, rec.Body.String(), want)
		}
	}
}
