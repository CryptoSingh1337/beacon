package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/logging"
)

type stubAuthorization struct {
	err        error
	targetErr  error
	targets    []domain.GetTargetQuery
	contexts   []context.Context
	queries    []domain.AuthorizeQuery
	orgQueries []domain.AuthorizeOrganizationQuery
}

func (s *stubAuthorization) GetTarget(ctx context.Context, query domain.GetTargetQuery) (domain.Target, error) {
	s.targets = append(s.targets, query)
	s.contexts = append(s.contexts, ctx)
	if s.targetErr != nil {
		return domain.Target{}, s.targetErr
	}
	target := domain.Target{Project: domain.Project{Id: 5, Key: query.ProjectKey}, Access: domain.Access{ProjectId: 5, ProjectKey: query.ProjectKey}}
	switch {
	case query.EnvironmentId == 0 && query.EnvironmentKey == "":
	case query.EnvironmentId == 9 || query.EnvironmentKey == "production":
		target.Environment = &domain.Environment{Id: 9, ProjectId: 5, Key: "production"}
	default:
		return domain.Target{}, domain.ErrNotFound
	}
	return target, nil
}

func (s *stubAuthorization) Authorize(_ context.Context, query domain.AuthorizeQuery) error {
	s.queries = append(s.queries, query)
	return s.err
}

func (s *stubAuthorization) AuthorizeOrganization(_ context.Context, query domain.AuthorizeOrganizationQuery) error {
	s.orgQueries = append(s.orgQueries, query)
	return s.err
}

func (s *stubAuthorization) ListProjectAccess(_ context.Context, _ domain.ListProjectAccessQuery) ([]domain.Access, error) {
	return nil, s.err
}

func (s *stubAuthorization) ListActions(_ context.Context) ([]domain.Action, error) {
	return nil, s.err
}

type stubOrganizations struct {
	err  error
	keys []string
}

func (s *stubOrganizations) CreateOrganization(_ context.Context, _ domain.CreateOrganizationCommand) (domain.Organization, error) {
	return domain.Organization{}, s.err
}

func (s *stubOrganizations) ListOrganizations(_ context.Context, _ domain.ListOrganizationsQuery) (domain.Page[domain.OrganizationWithRole], error) {
	return domain.Page[domain.OrganizationWithRole]{}, s.err
}

func (s *stubOrganizations) GetOrganization(_ context.Context, query domain.GetOrganizationQuery) (domain.Organization, error) {
	s.keys = append(s.keys, query.OrganizationKey)
	return domain.Organization{Id: 4, Key: query.OrganizationKey}, s.err
}

func (s *stubOrganizations) UpdateOrganization(_ context.Context, _ domain.UpdateOrganizationCommand) (domain.Organization, error) {
	return domain.Organization{}, s.err
}

func (s *stubOrganizations) DeleteOrganization(_ context.Context, _ domain.DeleteOrganizationCommand) error {
	return s.err
}

func signedIn(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("user", domain.User{Id: 3})
		c.Set(sessionKey, true)
		return next(c)
	}
}

func TestClientIpExtractor(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		sent   string
		ip     string
		want   string
	}{
		{"client ip with the secret", "proxy-secret", "proxy-secret", "203.0.113.7", "203.0.113.7"},
		{"wrong secret", "proxy-secret", "guess", "203.0.113.7", "198.51.100.1"},
		{"no secret sent", "proxy-secret", "", "203.0.113.7", "198.51.100.1"},
		{"no secret configured", "", "", "203.0.113.7", "198.51.100.1"},
		{"invalid client ip", "proxy-secret", "proxy-secret", "not-an-ip", "198.51.100.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/sign-in", nil)
			req.RemoteAddr = "10.0.0.5:4321"
			req.Header.Set("X-Forwarded-For", "203.0.113.9, 198.51.100.1")
			req.Header.Set(proxySecretHeader, tt.sent)
			req.Header.Set(clientIpHeader, tt.ip)
			if got := ClientIpExtractor(tt.secret)(req); got != tt.want {
				t.Fatalf("ClientIpExtractor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(logging.ContextHandler{Handler: slog.NewJSONHandler(&buf, nil)})
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(RequestIDMiddleware(), LoggingMiddleware(logger), middleware.Recover(), signedIn)
	guard := RequirePermission(&stubAuthorization{err: domain.ErrForbidden}, domain.FlagDelete)
	e.GET("/projects/:projectKey/environments/:environmentId", func(c *echo.Context) error { return nil }, guard)
	e.GET("/panic", func(c *echo.Context) error { panic("boom") })

	tests := []struct {
		path   string
		status int
		want   map[string]any
	}{
		{"/projects/checkout/environments/9", http.StatusForbidden, map[string]any{
			"level": "INFO", "action": domain.FlagDelete, "resource": "project/checkout/environment/production",
			"error": "permission denied", "remote_ip": "192.0.2.1",
		}},
		{"/panic", http.StatusInternalServerError, map[string]any{"level": "ERROR", "error": "boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			buf.Reset()
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			var line map[string]any
			if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
				t.Fatalf("log %q is not one JSON line: %v", buf.String(), err)
			}
			for key, want := range tt.want {
				if line[key] != want {
					t.Fatalf("%s = %v, want %v (line: %s)", key, line[key], want, buf.String())
				}
			}
			request, _ := line[logging.HttpKey].(map[string]any)
			if request["method"] != http.MethodGet || request["uri"] != tt.path || request["status"] != float64(tt.status) {
				t.Fatalf("http = %v, want GET %s with status %d", request, tt.path, tt.status)
			}
			if requestId := rec.Header().Get(echo.HeaderXRequestID); requestId == "" || line["request_id"] != requestId {
				t.Fatalf("request_id = %v, want the X-Request-Id header %q", line["request_id"], requestId)
			}
			if tt.path == "/panic" && !strings.Contains(fmt.Sprint(line[logging.StackKey]), "goroutine") {
				t.Fatalf("stack = %v, want a goroutine trace", line[logging.StackKey])
			}
		})
	}
}

func TestNoStoreMiddleware(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(NoStoreMiddleware)
	e.GET("/ok", func(c *echo.Context) error { return c.JSON(http.StatusOK, handlers.Response{}) })
	for _, path := range []string{"/ok", "/missing"} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s Cache-Control = %q, want no-store", path, rec.Header().Get("Cache-Control"))
		}
	}
}

func TestRequirePermission(t *testing.T) {
	ok := func(c *echo.Context) error {
		project, err := handlers.ContextProject(c)
		if err != nil {
			return err
		}
		if access, err := handlers.ContextAccess(c); err != nil || access.ProjectId != project.Id {
			return fmt.Errorf("access = %+v, %v, want the access to project %d", access, err, project.Id)
		}
		return c.String(http.StatusOK, project.Key)
	}
	okInEnvironment := func(c *echo.Context) error {
		if _, err := handlers.ContextEnvironment(c); err != nil {
			return err
		}
		return ok(c)
	}
	access := domain.Access{ProjectId: 5, ProjectKey: "checkout"}
	inProject := []domain.AuthorizeQuery{{Access: access, Action: domain.EnvironmentUpdate, Resource: "project/checkout"}}
	inEnvironment := []domain.AuthorizeQuery{{Access: access, Action: domain.EnvironmentUpdate, Resource: "project/checkout/environment/production"}}
	tests := []struct {
		name      string
		path      string
		user      bool
		targetErr error
		err       error
		status    int
		targets   []domain.GetTargetQuery
		want      []domain.AuthorizeQuery
	}{
		{"allowed", "/projects/checkout/environments/9", true, nil, nil, http.StatusOK, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout", EnvironmentId: 9}}, inEnvironment},
		{"allowed without an environment", "/projects/checkout", true, nil, nil, http.StatusOK, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout"}}, inProject},
		{"unknown key or not a member", "/projects/missing", true, domain.ErrNotFound, nil, http.StatusNotFound, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "missing"}}, nil},
		{"environment of another project", "/projects/checkout/environments/11", true, nil, nil, http.StatusNotFound, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout", EnvironmentId: 11}}, nil},
		{"denied", "/projects/checkout", true, nil, domain.ErrForbidden, http.StatusForbidden, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout"}}, inProject},
		{"denied in an environment", "/projects/checkout/environments/9", true, nil, domain.ErrForbidden, http.StatusForbidden, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout", EnvironmentId: 9}}, inEnvironment},
		{"invalid environment id", "/projects/checkout/environments/x", true, nil, nil, http.StatusBadRequest, nil, nil},
		{"allowed by environment key", "/projects/checkout/sdk/production", true, nil, nil, http.StatusOK, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout", EnvironmentKey: "production"}}, inEnvironment},
		{"unknown environment key", "/projects/checkout/sdk/staging", true, nil, nil, http.StatusNotFound, []domain.GetTargetQuery{{UserId: 3, ProjectKey: "checkout", EnvironmentKey: "staging"}}, nil},
		{"environment key with a NUL", "/projects/checkout/sdk/prod%00", true, nil, nil, http.StatusNotFound, nil, nil},
		{"not signed in", "/projects/checkout", false, nil, nil, http.StatusUnauthorized, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authorization := &stubAuthorization{err: tt.err, targetErr: tt.targetErr}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			if tt.user {
				e.Use(signedIn)
			}
			guard := RequirePermission(authorization, domain.EnvironmentUpdate)
			e.GET("/projects/:projectKey", ok, guard)
			e.GET("/projects/:projectKey/environments/:environmentId", okInEnvironment, guard)
			e.GET("/projects/:projectKey/sdk/:environmentKey", okInEnvironment, guard)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status == http.StatusOK && rec.Body.String() != "checkout" {
				t.Fatalf("handler saw project %q, want checkout", rec.Body.String())
			}
			if !slices.Equal(authorization.targets, tt.targets) {
				t.Fatalf("looked up targets %+v, want %+v", authorization.targets, tt.targets)
			}
			if !reflect.DeepEqual(authorization.queries, tt.want) {
				t.Fatalf("queries = %+v, want %+v", authorization.queries, tt.want)
			}
		})
	}
}

func TestRequireOrganizationPermission(t *testing.T) {
	ok := func(c *echo.Context) error {
		organization, err := handlers.ContextOrganization(c)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, organization.Key)
	}
	allowed := []domain.AuthorizeOrganizationQuery{{UserId: 3, OrganizationId: 4, Action: domain.OrganizationUpdate}}
	tests := []struct {
		name            string
		user            bool
		organizationErr error
		err             error
		status          int
		keys            []string
		want            []domain.AuthorizeOrganizationQuery
	}{
		{"allowed", true, nil, nil, http.StatusOK, []string{"acme"}, allowed},
		{"unknown key", true, domain.ErrNotFound, nil, http.StatusNotFound, []string{"acme"}, nil},
		{"denied", true, nil, domain.ErrForbidden, http.StatusForbidden, []string{"acme"}, allowed},
		{"not a member", true, nil, domain.ErrNotFound, http.StatusNotFound, []string{"acme"}, allowed},
		{"not signed in", false, nil, nil, http.StatusUnauthorized, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			organizations := &stubOrganizations{err: tt.organizationErr}
			authorization := &stubAuthorization{err: tt.err}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			if tt.user {
				e.Use(signedIn)
			}
			e.GET("/organizations/:orgKey", ok, RequireOrganizationPermission(organizations, authorization, domain.OrganizationUpdate))

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/organizations/acme", nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status == http.StatusOK && rec.Body.String() != "acme" {
				t.Fatalf("handler saw organization %q, want acme", rec.Body.String())
			}
			if !slices.Equal(organizations.keys, tt.keys) {
				t.Fatalf("looked up keys %v, want %v", organizations.keys, tt.keys)
			}
			if !slices.Equal(authorization.orgQueries, tt.want) {
				t.Fatalf("queries = %+v, want %+v", authorization.orgQueries, tt.want)
			}
		})
	}
}

var projectApiKey = domain.AuthenticatedApiKey{Id: 12, Name: "checkout-service", ProjectId: 5, ProjectKey: "checkout", Scopes: []string{domain.EnvironmentUpdate}, CreatedBy: 3}

func withProjectApiKey(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("user", projectApiKey)
		return next(c)
	}
}

func withUserApiKey(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("user", domain.User{Id: 3})
		return next(c)
	}
}

type stubAuthService struct {
	port.AuthService
	err         error
	tokens      []string
	keys        []string
	userKeys    []string
	oauthTokens []string
}

func (s *stubAuthService) VerifyAccessToken(_ context.Context, query domain.VerifyAccessTokenQuery) (domain.User, error) {
	s.tokens = append(s.tokens, query.AccessToken)
	return domain.User{Id: 3}, s.err
}

func (s *stubAuthService) VerifyApiKey(_ context.Context, query domain.VerifyApiKeyQuery) (domain.AuthenticatedApiKey, error) {
	s.keys = append(s.keys, query.Key)
	return projectApiKey, s.err
}

func (s *stubAuthService) VerifyUserApiKey(_ context.Context, query domain.VerifyApiKeyQuery) (domain.User, domain.UserApiKey, error) {
	s.userKeys = append(s.userKeys, query.Key)
	return domain.User{Id: 3}, domain.UserApiKey{Id: 7, UserId: 3, Name: "laptop"}, s.err
}

func (s *stubAuthService) VerifyOAuthToken(_ context.Context, query domain.VerifyOAuthTokenQuery) (domain.User, domain.OAuthGrant, error) {
	s.oauthTokens = append(s.oauthTokens, query.Token)
	return domain.User{Id: 3}, domain.OAuthGrant{Id: 4, UserId: 3, ClientName: "Claude"}, s.err
}

func TestAuthMiddleware(t *testing.T) {
	whoami := func(c *echo.Context) error {
		userId, err := handlers.ContextUserId(c)
		if err != nil {
			return err
		}
		_, projectKey := handlers.ContextApiKey(c)
		session, _ := c.Get(sessionKey).(bool)
		apiKeyId := "none"
		if id := domain.ApiKeyIdFrom(c.Request().Context()); id != nil {
			apiKeyId = fmt.Sprint(*id)
		}
		mcpName := "none"
		if called := domain.McpFrom(c.Request().Context()); called != nil {
			mcpName = called.Name
		}
		return c.String(http.StatusOK, fmt.Sprintf("user %d, project key %t, session %t, audit key %s, mcp %s", userId, projectKey, session, apiKeyId, mcpName))
	}
	me := func(c *echo.Context) error {
		user, err := handlers.ContextUser(c)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, fmt.Sprint(user.Id))
	}
	tests := []struct {
		name     string
		path     string
		header   string
		err      error
		status   int
		body     string
		tokens   []string
		keys     []string
		userKeys []string
	}{
		{"access token", "/whoami", "Bearer eyJhbGci", nil, http.StatusOK, "user 3, project key false, session true, audit key none, mcp none", []string{"eyJhbGci"}, nil, nil},
		{"personal key", "/whoami", "Bearer bcn_u_k3vqzbxr", nil, http.StatusOK, "user 3, project key false, session false, audit key none, mcp none", nil, nil, []string{"bcn_u_k3vqzbxr"}},
		{"project key", "/whoami", "Bearer bcn_k3vqzbxr", nil, http.StatusOK, "user 3, project key true, session false, audit key 12, mcp none", nil, []string{"bcn_k3vqzbxr"}, nil},
		{"project key on a user route", "/me", "Bearer bcn_k3vqzbxr", nil, http.StatusForbidden, `{"error":{"message":"permission denied: project API keys can't call this route"}}` + "\n", nil, []string{"bcn_k3vqzbxr"}, nil},
		{"personal key on a user route", "/me", "Bearer bcn_u_k3vqzbxr", nil, http.StatusOK, "3", nil, nil, []string{"bcn_u_k3vqzbxr"}},
		{"revoked key", "/whoami", "Bearer bcn_k3vqzbxr", fmt.Errorf("%w: API key was revoked", domain.ErrInvalidToken), http.StatusUnauthorized, `{"error":{"message":"invalid or expired token: API key was revoked"}}` + "\n", nil, []string{"bcn_k3vqzbxr"}, nil},
		{"no credentials", "/whoami", "", nil, http.StatusUnauthorized, "", nil, nil, nil},
		{"public path", "/healthz", "Bearer bcn_k3vqzbxr", nil, http.StatusOK, "", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &stubAuthService{err: tt.err}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(AuthMiddleware(auth, []string{"/healthz"}, ""))
			e.GET("/whoami", whoami)
			e.GET("/me", me)
			e.GET("/healthz", func(c *echo.Context) error {
				return c.NoContent(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if tt.body != "" && rec.Body.String() != tt.body {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tt.body)
			}
			if !slices.Equal(auth.tokens, tt.tokens) || !slices.Equal(auth.keys, tt.keys) || !slices.Equal(auth.userKeys, tt.userKeys) {
				t.Fatalf("verified tokens %v, project keys %v, personal keys %v; want %v, %v, %v", auth.tokens, auth.keys, auth.userKeys, tt.tokens, tt.keys, tt.userKeys)
			}
		})
	}
}

func TestAuthMiddleware_OAuthToken(t *testing.T) {
	whoami := func(c *echo.Context) error {
		user, err := handlers.ContextUser(c)
		if err != nil {
			return err
		}
		session, _ := c.Get(sessionKey).(bool)
		return c.String(http.StatusOK, fmt.Sprintf("user %d, session %t", user.Id, session))
	}
	tests := []struct {
		name     string
		path     string
		err      error
		status   int
		body     string
		verified bool
	}{
		{"on /mcp", "/mcp", nil, http.StatusOK, "user 3, session false", true},
		{"on another route", "/projects", nil, http.StatusForbidden, `{"error":{"message":"permission denied: OAuth tokens work only through /mcp"}}` + "\n", false},
		{"revoked", "/mcp", fmt.Errorf("%w: OAuth grant was revoked", domain.ErrInvalidToken), http.StatusUnauthorized,
			`{"error":{"message":"invalid or expired token: OAuth grant was revoked"}}` + "\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &stubAuthService{err: tt.err}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(AuthMiddleware(auth, nil, ""))
			e.POST("/mcp", whoami)
			e.POST("/projects", whoami)

			req := httptest.NewRequest(http.MethodPost, tt.path, nil)
			req.Header.Set("Authorization", "Bearer bcn_o_k3vqzbxr")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.status || rec.Body.String() != tt.body {
				t.Fatalf("response = %d %q, want %d %q", rec.Code, rec.Body.String(), tt.status, tt.body)
			}
			if tt.verified != slices.Equal(auth.oauthTokens, []string{"bcn_o_k3vqzbxr"}) || len(auth.keys) != 0 || len(auth.userKeys) != 0 || len(auth.tokens) != 0 {
				t.Fatalf("verified OAuth tokens %v, project keys %v, personal keys %v, access tokens %v; want the OAuth token verified %v",
					auth.oauthTokens, auth.keys, auth.userKeys, auth.tokens, tt.verified)
			}
		})
	}
}

func TestAuthMiddleware_McpChallenge(t *testing.T) {
	challenge := `Bearer resource_metadata="https://api.beacon.dev/.well-known/oauth-protected-resource/mcp"`
	tests := []struct {
		name   string
		path   string
		header string
		err    error
		status int
		want   string
	}{
		{"no credential on /mcp", "/mcp", "", nil, http.StatusUnauthorized, challenge},
		{"malformed credential on /mcp", "/mcp", "Basic YTpi", nil, http.StatusUnauthorized, challenge},
		{"expired token on /mcp", "/mcp", "Bearer bcn_o_k3vqzbxr", fmt.Errorf("%w: OAuth token is expired", domain.ErrInvalidToken), http.StatusUnauthorized, challenge},
		{"revoked key on /mcp", "/mcp", "Bearer bcn_u_k3vqzbxr", fmt.Errorf("%w: API key was revoked", domain.ErrInvalidToken), http.StatusUnauthorized, challenge},
		{"locked user on /mcp", "/mcp", "Bearer bcn_u_k3vqzbxr", domain.ErrUserLocked, http.StatusForbidden, ""},
		{"no credential elsewhere", "/projects", "", nil, http.StatusUnauthorized, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(AuthMiddleware(&stubAuthService{err: tt.err}, nil, "https://api.beacon.dev/.well-known/oauth-protected-resource/mcp"))
			e.POST("/mcp", func(c *echo.Context) error { return c.NoContent(http.StatusOK) })
			e.POST("/projects", func(c *echo.Context) error { return c.NoContent(http.StatusOK) })

			req := httptest.NewRequest(http.MethodPost, tt.path, nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.status || rec.Header().Get("WWW-Authenticate") != tt.want {
				t.Fatalf("response = %d with WWW-Authenticate %q, want %d with %q", rec.Code, rec.Header().Get("WWW-Authenticate"), tt.status, tt.want)
			}
		})
	}
}

func TestRequirePermission_ApiKey(t *testing.T) {
	authorization := &stubAuthorization{}
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(withProjectApiKey)
	e.GET("/projects/:projectKey/environments/:environmentId", func(c *echo.Context) error {
		userId, err := handlers.ContextUserId(c)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, fmt.Sprint(userId))
	}, RequirePermission(authorization, domain.EnvironmentUpdate))

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/projects/checkout/environments/9", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "3" {
		t.Fatalf("status = %d, body = %s, want 200 acting as the key's creator, user 3", rec.Code, rec.Body.String())
	}
	if len(authorization.targets) != 1 {
		t.Fatalf("looked up targets %+v, want one", authorization.targets)
	}
	query := authorization.targets[0]
	if query.UserId != 0 || query.ApiKey == nil || !reflect.DeepEqual(*query.ApiKey, projectApiKey) || query.ProjectKey != "checkout" || query.EnvironmentId != 9 {
		t.Fatalf("target query = %+v, want the key, project checkout and environment 9", query)
	}
	want := []domain.AuthorizeQuery{{Access: domain.Access{ProjectId: 5, ProjectKey: "checkout"}, Action: domain.EnvironmentUpdate, Resource: "project/checkout/environment/production"}}
	if !reflect.DeepEqual(authorization.queries, want) {
		t.Fatalf("queries = %+v, want %+v", authorization.queries, want)
	}
}

func TestSessionOnly(t *testing.T) {
	tests := []struct {
		name       string
		credential echo.MiddlewareFunc
		status     int
	}{
		{"session", signedIn, http.StatusOK},
		{"personal key", withUserApiKey, http.StatusForbidden},
		{"project key", withProjectApiKey, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(tt.credential)
			e.POST("/change-password", func(c *echo.Context) error { return c.NoContent(http.StatusOK) }, SessionOnly)

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/change-password", nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status == http.StatusForbidden && rec.Body.String() != `{"error":{"message":"permission denied: this route needs a signed-in session"}}`+"\n" {
				t.Fatalf("body = %s, want the session message", rec.Body.String())
			}
		})
	}
}
