package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/inbound/rest/handlers"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

func TestRegisterRoutes_RateLimitsAuthRoutesPerIP(t *testing.T) {
	e := echo.New()
	RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})

	for i := range authRequestsPerMinute {
		if status := postFrom(e, "/sign-in", "203.0.113.7:1234"); status != http.StatusBadRequest {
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
		{"same IP on the code step", "/sign-in/mfa", "203.0.113.7:1234", http.StatusTooManyRequests},
		{"same IP on an unlimited route", "/refresh-token", "203.0.113.7:1234", http.StatusBadRequest},
		{"another IP", "/sign-in", "203.0.113.8:1234", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status := postFrom(e, tt.path, tt.remoteAddr); status != tt.want {
				t.Fatalf("status = %d, want %d", status, tt.want)
			}
		})
	}
}

func TestRegisterRoutes_RateLimitsIpv6PerPrefix(t *testing.T) {
	e := echo.New()
	RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})

	for i := range authRequestsPerMinute {
		if status := postFrom(e, "/sign-in", "[2001:db8:1:2::7]:1234"); status != http.StatusBadRequest {
			t.Fatalf("request %d status = %d, want %d", i+1, status, http.StatusBadRequest)
		}
	}
	tests := []struct {
		name       string
		remoteAddr string
		want       int
	}{
		{"another address in the same /64", "[2001:db8:1:2::8]:1234", http.StatusTooManyRequests},
		{"another /64", "[2001:db8:1:3::7]:1234", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status := postFrom(e, "/sign-in", tt.remoteAddr); status != tt.want {
				t.Fatalf("status = %d, want %d", status, tt.want)
			}
		})
	}
}

func TestRegisterRoutes_RateLimitsEvaluatePerIP(t *testing.T) {
	e := echo.New()
	RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})

	for i := range evaluateRequestsPerMinute {
		if status := postFrom(e, "/evaluate", "203.0.113.7:1234"); status != http.StatusBadRequest {
			t.Fatalf("request %d status = %d, want %d", i+1, status, http.StatusBadRequest)
		}
	}
	tests := []struct {
		name       string
		path       string
		remoteAddr string
		want       int
	}{
		{"same IP past the limit", "/evaluate", "203.0.113.7:1234", http.StatusTooManyRequests},
		{"same IP on an auth route", "/sign-in", "203.0.113.7:1234", http.StatusBadRequest},
		{"another IP", "/evaluate", "203.0.113.8:1234", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status := postFrom(e, tt.path, tt.remoteAddr); status != tt.want {
				t.Fatalf("status = %d, want %d", status, tt.want)
			}
		})
	}
}

func postFrom(e *echo.Echo, path, remoteAddr string) int {
	req := httptest.NewRequest(http.MethodPost, path, nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec.Code
}

func TestRegisterRoutes_GuardsProjectRoutes(t *testing.T) {
	actions := map[string]string{
		"GET /projects/:projectKey":                                                                      domain.ProjectRead,
		"PUT /projects/:projectKey":                                                                      domain.ProjectUpdate,
		"DELETE /projects/:projectKey":                                                                   domain.ProjectDelete,
		"GET /projects/:projectKey/access":                                                               domain.ProjectRead,
		"POST /projects/:projectKey/environments":                                                        domain.EnvironmentCreate,
		"GET /projects/:projectKey/environments":                                                         domain.ProjectRead,
		"PUT /projects/:projectKey/environments/:environmentId":                                          domain.EnvironmentUpdate,
		"DELETE /projects/:projectKey/environments/:environmentId":                                       domain.EnvironmentDelete,
		"PUT /projects/:projectKey/environment-protection":                                               domain.EnvironmentProtect,
		"GET /projects/:projectKey/change-requests":                                                      domain.ProjectRead,
		"GET /projects/:projectKey/change-requests/:changeRequestId":                                     domain.ProjectRead,
		"POST /projects/:projectKey/change-requests/:changeRequestId/approve":                            domain.ProjectRead,
		"POST /projects/:projectKey/change-requests/:changeRequestId/close":                              domain.ProjectRead,
		"POST /projects/:projectKey/environments/:environmentId/flags":                                   domain.FlagCreate,
		"GET /projects/:projectKey/environments/:environmentId/flags":                                    domain.EnvironmentRead,
		"GET /projects/:projectKey/environments/:environmentId/flag-tags":                                domain.EnvironmentRead,
		"POST /projects/:projectKey/environments/:environmentId/flags/archive":                           domain.FlagUpdate,
		"POST /projects/:projectKey/environments/:environmentId/flags/unarchive":                         domain.FlagUpdate,
		"GET /projects/:projectKey/environments/:environmentId/flags/compare":                            domain.EnvironmentRead,
		"POST /projects/:projectKey/environments/:environmentId/flags/promote":                           domain.FlagUpdate,
		"GET /projects/:projectKey/environments/:environmentId/flags/:flagId":                            domain.EnvironmentRead,
		"POST /projects/:projectKey/environments/:environmentId/flags/:flagId/test":                      domain.EnvironmentRead,
		"PUT /projects/:projectKey/environments/:environmentId/flags/:flagId":                            domain.FlagUpdate,
		"GET /projects/:projectKey/environments/:environmentId/flags/:flagId/versions":                   domain.EnvironmentRead,
		"POST /projects/:projectKey/environments/:environmentId/flags/:flagId/versions/:version/restore": domain.FlagUpdate,
		"PATCH /projects/:projectKey/environments/:environmentId/flags/:flagId":                          domain.FlagUpdate,
		"DELETE /projects/:projectKey/environments/:environmentId/flags/:flagId":                         domain.FlagDelete,
		"POST /projects/:projectKey/sdk/:environmentKey/tokens":                                          domain.EnvironmentRead,
		"GET /projects/:projectKey/sdk/:environmentKey/state":                                            domain.EnvironmentRead,
		"POST /projects/:projectKey/invitations":                                                         domain.MemberInvite,
		"GET /projects/:projectKey/invitations":                                                          domain.MemberInvite,
		"GET /projects/:projectKey/invitations/roles":                                                    domain.MemberInvite,
		"DELETE /projects/:projectKey/invitations/:invitationId":                                         domain.MemberInvite,
		"GET /projects/:projectKey/members":                                                              domain.ProjectRead,
		"PUT /projects/:projectKey/members/:userId/roles":                                                domain.MemberManage,
		"PUT /projects/:projectKey/members/:userId/policy":                                               domain.MemberManage,
		"DELETE /projects/:projectKey/members/:userId/policy":                                            domain.MemberManage,
		"DELETE /projects/:projectKey/members/:userId":                                                   domain.MemberRemove,
		"GET /projects/:projectKey/policies":                                                             domain.ProjectRead,
		"POST /projects/:projectKey/policies":                                                            domain.PolicyManage,
		"PUT /projects/:projectKey/policies/:policyId":                                                   domain.PolicyManage,
		"DELETE /projects/:projectKey/policies/:policyId":                                                domain.PolicyManage,
		"GET /projects/:projectKey/attributes":                                                           domain.ProjectRead,
		"POST /projects/:projectKey/attributes":                                                          domain.AttributeManage,
		"POST /projects/:projectKey/attributes/import":                                                   domain.AttributeManage,
		"POST /projects/:projectKey/attributes/check":                                                    domain.ProjectRead,
		"PUT /projects/:projectKey/attributes/:attributeId":                                              domain.AttributeManage,
		"DELETE /projects/:projectKey/attributes/:attributeId":                                           domain.AttributeManage,
		"GET /projects/:projectKey/rollout-strategies":                                                   domain.ProjectRead,
		"POST /projects/:projectKey/rollout-strategies":                                                  domain.RolloutStrategyManage,
		"PUT /projects/:projectKey/rollout-strategies/:strategyId":                                       domain.RolloutStrategyManage,
		"DELETE /projects/:projectKey/rollout-strategies/:strategyId":                                    domain.RolloutStrategyManage,
		"GET /projects/:projectKey/segments":                                                             domain.ProjectRead,
		"POST /projects/:projectKey/segments":                                                            domain.SegmentManage,
		"PUT /projects/:projectKey/segments/:segmentId":                                                  domain.SegmentManage,
		"DELETE /projects/:projectKey/segments/:segmentId":                                               domain.SegmentManage,
		"GET /projects/:projectKey/segments/:segmentId/flags":                                            domain.ProjectRead,
		"GET /projects/:projectKey/attributes/:attributeId/flags":                                        domain.ProjectRead,
		"GET /projects/:projectKey/attributes/:attributeId/segments":                                     domain.ProjectRead,
		"GET /projects/:projectKey/roles":                                                                domain.ProjectRead,
		"POST /projects/:projectKey/roles":                                                               domain.RoleManage,
		"PUT /projects/:projectKey/roles/:roleId":                                                        domain.RoleManage,
		"DELETE /projects/:projectKey/roles/:roleId":                                                     domain.RoleManage,
		"POST /projects/:projectKey/api-keys":                                                            domain.ApiKeyCreate,
		"GET /projects/:projectKey/api-keys":                                                             domain.ApiKeyRead,
		"DELETE /projects/:projectKey/api-keys/:apiKeyId":                                                domain.ApiKeyRevoke,
		"GET /projects/:projectKey/audit-log":                                                            domain.ProjectAuditLogRead,
	}
	authorization := &stubAuthorization{err: domain.ErrForbidden}
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(signedIn)
	RegisterRoutes(e, port.Services{AuthorizationService: authorization}, "X-API-Version", handlers.OAuthServer{})

	guarded := 0
	for _, route := range e.Router().Routes() {
		name := route.Method + " " + route.Path
		if !slices.Contains(route.Parameters, "projectKey") || name == "DELETE /projects/:projectKey/members/me" {
			continue
		}
		guarded++
		t.Run(name, func(t *testing.T) {
			action, ok := actions[name]
			if !ok {
				t.Fatalf("no action listed for %s", name)
			}
			inEnvironment := slices.Contains(route.Parameters, "environmentId") || slices.Contains(route.Parameters, "environmentKey")
			if inEnvironment != (domain.ActionResourceTypes[action] == domain.ENVIRONMENT) {
				t.Fatalf("%s names environmentId or environmentKey = %v, but %s has resource type %q", name, inEnvironment, action, domain.ActionResourceTypes[action])
			}
			authorization.queries = nil
			params := []any{}
			for _, parameter := range route.Parameters {
				switch parameter {
				case "projectKey":
					params = append(params, "checkout")
				case "environmentKey":
					params = append(params, "production")
				default:
					params = append(params, 9)
				}
			}
			req := httptest.NewRequest(route.Method, route.Reverse(params...), nil)
			req.Header.Set("X-API-Version", "1.0")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
			}
			want := domain.AuthorizeQuery{Access: domain.Access{ProjectId: 5, ProjectKey: "checkout"}, Action: action, Resource: "project/checkout"}
			if inEnvironment {
				want.Resource = "project/checkout/environment/production"
			}
			if !reflect.DeepEqual(authorization.queries, []domain.AuthorizeQuery{want}) {
				t.Fatalf("queries = %+v, want [%+v]", authorization.queries, want)
			}
		})
	}
	if guarded != len(actions) {
		t.Fatalf("found %d routes with a projectKey, want %d", guarded, len(actions))
	}
}

type stubMembers struct{}

func (s *stubMembers) ListMembers(_ context.Context, _ domain.ListMembersQuery) (domain.Page[domain.Member], error) {
	return domain.Page[domain.Member]{}, nil
}

func (s *stubMembers) SetMemberRoles(_ context.Context, _ domain.SetMemberRolesCommand) (domain.Member, error) {
	return domain.Member{}, nil
}

func (s *stubMembers) SetMemberPolicy(_ context.Context, _ domain.SetMemberPolicyCommand) (domain.Member, error) {
	return domain.Member{}, nil
}

func (s *stubMembers) RemoveMemberPolicy(_ context.Context, _ domain.RemoveMemberPolicyCommand) (domain.Member, error) {
	return domain.Member{}, nil
}

func (s *stubMembers) RemoveMember(_ context.Context, _ domain.RemoveMemberCommand) error {
	return nil
}

func (s *stubMembers) LeaveProject(_ context.Context, _ domain.LeaveProjectCommand) error {
	return nil
}

func TestRegisterRoutes_LeavingAProjectNeedsNoAction(t *testing.T) {
	authorization := &stubAuthorization{err: domain.ErrForbidden}
	members := &stubMembers{}
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(signedIn)
	RegisterRoutes(e, port.Services{AuthorizationService: authorization, MemberService: members}, "X-API-Version", handlers.OAuthServer{})

	req := httptest.NewRequest(http.MethodDelete, "/projects/checkout/members/me", nil)
	req.Header.Set("X-API-Version", "1.0")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s, want %d", rec.Code, rec.Body.String(), http.StatusOK)
	}
	if len(authorization.queries) != 0 {
		t.Fatalf("queries = %+v, want no permission check", authorization.queries)
	}
}

func TestRegisterRoutes_GuardsOrganizationRoutes(t *testing.T) {
	actions := map[string]string{
		"GET /organizations/:orgKey":                              domain.OrganizationRead,
		"PUT /organizations/:orgKey":                              domain.OrganizationUpdate,
		"DELETE /organizations/:orgKey":                           domain.OrganizationDelete,
		"GET /organizations/:orgKey/members":                      domain.OrganizationRead,
		"PUT /organizations/:orgKey/members/:userId":              domain.OrganizationMemberManage,
		"DELETE /organizations/:orgKey/members/:userId":           domain.OrganizationMemberManage,
		"DELETE /organizations/:orgKey/members/me":                domain.OrganizationRead,
		"POST /organizations/:orgKey/invitations":                 domain.OrganizationMemberManage,
		"GET /organizations/:orgKey/invitations":                  domain.OrganizationMemberManage,
		"DELETE /organizations/:orgKey/invitations/:invitationId": domain.OrganizationMemberManage,
		"POST /organizations/:orgKey/projects":                    domain.ProjectCreate,
		"GET /organizations/:orgKey/projects":                     domain.OrganizationRead,
		"GET /organizations/:orgKey/audit-log":                    domain.OrganizationAuditLogRead,
	}
	authorization := &stubAuthorization{err: domain.ErrForbidden}
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(signedIn)
	RegisterRoutes(e, port.Services{OrganizationService: &stubOrganizations{}, AuthorizationService: authorization}, "X-API-Version", handlers.OAuthServer{})

	guarded := 0
	for _, route := range e.Router().Routes() {
		name := route.Method + " " + route.Path
		if !slices.Contains(route.Parameters, "orgKey") {
			continue
		}
		guarded++
		t.Run(name, func(t *testing.T) {
			action, ok := actions[name]
			if !ok {
				t.Fatalf("no action listed for %s", name)
			}
			authorization.orgQueries = nil
			req := httptest.NewRequest(route.Method, route.Reverse("acme", 9), nil)
			req.Header.Set("X-API-Version", "1.0")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
			}
			want := domain.AuthorizeOrganizationQuery{UserId: 3, OrganizationId: 4, Action: action}
			if !slices.Equal(authorization.orgQueries, []domain.AuthorizeOrganizationQuery{want}) {
				t.Fatalf("queries = %+v, want [%+v]", authorization.orgQueries, want)
			}
		})
	}
	if guarded != len(actions) {
		t.Fatalf("found %d routes with an orgKey, want %d", guarded, len(actions))
	}
}

func TestRegisterRoutes_ListsWithoutAProjectKey(t *testing.T) {
	for _, path := range []string{"/projects/access", "/actions"} {
		t.Run(path, func(t *testing.T) {
			authorization := &stubAuthorization{}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(signedIn)
			RegisterRoutes(e, port.Services{AuthorizationService: authorization}, "X-API-Version", handlers.OAuthServer{})

			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("X-API-Version", "1.0")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK || rec.Body.String() != "{\"data\":[]}\n" {
				t.Fatalf("status = %d, body = %s, want 200 with an empty list", rec.Code, rec.Body.String())
			}
			if len(authorization.queries) != 0 {
				t.Fatalf("queries = %+v, want no permission check", authorization.queries)
			}
		})
	}
}

func TestRegisterRoutes_MeRoutesRequireUserAndVersion(t *testing.T) {
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/me"},
		{http.MethodPut, "/me"},
		{http.MethodPost, "/me/api-keys"},
		{http.MethodGet, "/me/api-keys"},
		{http.MethodDelete, "/me/api-keys/7"},
		{http.MethodGet, "/me/totp"},
		{http.MethodPost, "/me/totp/setup"},
		{http.MethodPost, "/me/totp/enable"},
		{http.MethodPost, "/me/totp/disable"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c *echo.Context) error {
					c.Set(sessionKey, true)
					return next(c)
				}
			})
			RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})
			for _, version := range []string{"", "1.0"} {
				req := httptest.NewRequest(route.method, route.path, nil)
				req.Header.Set("X-API-Version", version)
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)
				want := http.StatusBadRequest
				if version == "1.0" {
					want = http.StatusUnauthorized
				}
				if rec.Code != want {
					t.Fatalf("version %q = %d, %s; want %d", version, rec.Code, rec.Body.String(), want)
				}
			}
		})
	}
}

func TestRegisterRoutes_SessionOnlyRoutes(t *testing.T) {
	sessionOnly := map[string]bool{
		"GET /healthz":                  false,
		"POST /mcp":                     false,
		"POST /evaluate":                false,
		"POST /sign-up":                 false,
		"POST /sign-in":                 false,
		"POST /sign-in/google":          false,
		"POST /sign-in/mfa":             false,
		"POST /refresh-token":           false,
		"POST /verify-email":            false,
		"POST /forgot-password":         false,
		"POST /reset-password":          false,
		"POST /change-password":         true,
		"POST /sign-out-all":            true,
		"GET /me":                       false,
		"PUT /me":                       true,
		"GET /me/totp":                  true,
		"POST /me/totp/setup":           true,
		"POST /me/totp/enable":          true,
		"POST /me/totp/disable":         true,
		"GET /me/deletion":              true,
		"DELETE /me":                    true,
		"POST /me/api-keys":             true,
		"GET /me/api-keys":              true,
		"DELETE /me/api-keys/:apiKeyId": true,
		"GET /.well-known/oauth-protected-resource":                           false,
		"GET /.well-known/oauth-protected-resource/mcp":                       false,
		"GET /.well-known/oauth-authorization-server":                         false,
		"POST /oauth/register":                                                false,
		"POST /oauth/token":                                                   false,
		"GET /oauth/authorize":                                                true,
		"POST /oauth/authorize":                                               true,
		"GET /me/oauth-grants":                                                true,
		"DELETE /me/oauth-grants/:grantId":                                    true,
		"POST /organizations":                                                 false,
		"GET /organizations":                                                  false,
		"PUT /organizations/:orgKey/members/:userId":                          true,
		"POST /organizations/:orgKey/invitations":                             true,
		"POST /accept-organization-invitation":                                false,
		"GET /projects":                                                       false,
		"GET /projects/access":                                                false,
		"GET /actions":                                                        false,
		"POST /projects/:projectKey/invitations":                              true,
		"POST /accept-invitation":                                             false,
		"PUT /projects/:projectKey/members/:userId/roles":                     true,
		"PUT /projects/:projectKey/members/:userId/policy":                    true,
		"DELETE /projects/:projectKey/members/:userId/policy":                 true,
		"PUT /projects/:projectKey/policies/:policyId":                        true,
		"PUT /projects/:projectKey/roles/:roleId":                             true,
		"POST /projects/:projectKey/api-keys":                                 true,
		"GET /projects/:projectKey/api-keys":                                  true,
		"DELETE /projects/:projectKey/api-keys/:apiKeyId":                     true,
		"PUT /projects/:projectKey/environment-protection":                    true,
		"POST /projects/:projectKey/change-requests/:changeRequestId/approve": true,
		"POST /projects/:projectKey/change-requests/:changeRequestId/close":   true,
	}
	routes := echo.New()
	RegisterRoutes(routes, port.Services{}, "X-API-Version", handlers.OAuthServer{})
	for _, route := range routes.Router().Routes() {
		name := route.Method + " " + route.Path
		needsSession, listed := sessionOnly[name]
		if !listed && (slices.Contains(route.Parameters, "projectKey") || slices.Contains(route.Parameters, "orgKey")) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			if !listed {
				t.Fatalf("no session rule listed for %s", name)
			}
			if !needsSession {
				return
			}
			for _, credential := range []echo.MiddlewareFunc{withUserApiKey, withProjectApiKey} {
				e := echo.New()
				e.HTTPErrorHandler = handlers.ErrorHandler
				e.Use(credential)
				RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})

				req := httptest.NewRequest(route.Method, route.Reverse(7, 7), nil)
				req.Header.Set("X-API-Version", "1.0")
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)
				if rec.Code != http.StatusForbidden || rec.Body.String() != `{"error":{"message":"permission denied: this route needs a signed-in session"}}`+"\n" {
					t.Fatalf("status = %d, body = %s, want 403 asking for a session", rec.Code, rec.Body.String())
				}
			}
		})
	}
}

func TestRegisterRoutes_PersonalKeyReadsTheUser(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(withUserApiKey)
	RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("X-API-Version", "1.0")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s, want 200", rec.Code, rec.Body.String())
	}
}

func TestRegisterRoutes_ProjectKeyOnlyInProjects(t *testing.T) {
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/me"},
		{http.MethodGet, "/projects"},
		{http.MethodGet, "/projects/access"},
		{http.MethodPost, "/organizations"},
		{http.MethodGet, "/organizations/acme"},
		{http.MethodPost, "/accept-invitation"},
		{http.MethodDelete, "/projects/checkout/members/me"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			authorization := &stubAuthorization{}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(withProjectApiKey)
			RegisterRoutes(e, port.Services{AuthorizationService: authorization, OrganizationService: &stubOrganizations{}}, "X-API-Version", handlers.OAuthServer{})

			req := httptest.NewRequest(route.method, route.path, strings.NewReader(`{}`))
			req.Header.Set("X-API-Version", "1.0")
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden || rec.Body.String() != `{"error":{"message":"permission denied: project API keys can't call this route"}}`+"\n" {
				t.Fatalf("status = %d, body = %s, want 403 for a project key", rec.Code, rec.Body.String())
			}
		})
	}
}

func callMcpTool(t *testing.T, e *echo.Echo, authorization string, tool string, arguments map[string]any) (bool, string) {
	t.Helper()
	request, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": arguments}})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(request))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("Accept", "application/json, text/event-stream")
	if authorization != "" {
		req.Header.Set(echo.HeaderAuthorization, authorization)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s, want 200", rec.Code, rec.Body.String())
	}
	var response struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || len(response.Result.Content) != 1 {
		t.Fatalf("body = %s, want one tool result", rec.Body.String())
	}
	return response.Result.IsError, response.Result.Content[0].Text
}

func TestRegisterRoutes_McpToolsUseTheRouteGuard(t *testing.T) {
	authorization := &stubAuthorization{err: domain.ErrForbidden}
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(signedIn)
	RegisterRoutes(e, port.Services{AuthorizationService: authorization}, "X-API-Version", handlers.OAuthServer{})

	isError, text := callMcpTool(t, e, "", "get_flag", map[string]any{"project_key": "checkout", "environment_id": 9, "flag_id": 7})

	if !isError || text != "403 permission denied" {
		t.Fatalf("result = %v %q, want the route's 403", isError, text)
	}
	want := domain.AuthorizeQuery{Access: domain.Access{ProjectId: 5, ProjectKey: "checkout"}, Action: domain.EnvironmentRead, Resource: "project/checkout/environment/production"}
	if !reflect.DeepEqual(authorization.queries, []domain.AuthorizeQuery{want}) {
		t.Fatalf("queries = %+v, want [%+v]", authorization.queries, want)
	}
}

func TestRegisterRoutes_McpToolsRefuseAProjectKeyOutsideProjects(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(withProjectApiKey)
	RegisterRoutes(e, port.Services{AuthorizationService: &stubAuthorization{}}, "X-API-Version", handlers.OAuthServer{})

	isError, text := callMcpTool(t, e, "", "list_projects", map[string]any{})

	if !isError || text != "403 permission denied: project API keys can't call this route" {
		t.Fatalf("result = %v %q, want the route's 403 for a project key", isError, text)
	}
}

func TestRegisterRoutes_McpAnswersOnlyPost(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(signedIn)
	RegisterRoutes(e, port.Services{}, "X-API-Version", handlers.OAuthServer{})

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/mcp", nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, body = %s, want 405", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestRegisterRoutes_McpToolsTakeAnOAuthToken(t *testing.T) {
	auth := &stubAuthService{}
	authorization := &stubAuthorization{err: domain.ErrForbidden}
	e := echo.New()
	e.HTTPErrorHandler = handlers.ErrorHandler
	e.Use(AuthMiddleware(auth, nil, ""))
	RegisterRoutes(e, port.Services{AuthorizationService: authorization}, "X-API-Version", handlers.OAuthServer{})

	isError, text := callMcpTool(t, e, "Bearer bcn_o_k3vqzbxr", "get_flag", map[string]any{"project_key": "checkout", "environment_id": 9, "flag_id": 7})

	if !isError || text != "403 permission denied" {
		t.Fatalf("result = %v %q, want the route guard's 403 for the token's user", isError, text)
	}
	if !slices.Equal(auth.oauthTokens, []string{"bcn_o_k3vqzbxr", "bcn_o_k3vqzbxr"}) || len(authorization.queries) != 1 {
		t.Fatalf("verified %v with %d guard checks, want the token on /mcp and on the tool's route", auth.oauthTokens, len(authorization.queries))
	}
}

func TestRegisterRoutes_McpToolsMarkTheirChanges(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
		mcp           *domain.AuditMcp
		apiKeyId      *uint64
	}{
		{"OAuth token", "Bearer bcn_o_k3vqzbxr", &domain.AuditMcp{Id: 4, Name: "Claude"}, nil},
		{"personal key", "Bearer bcn_u_k3vqzbxr", &domain.AuditMcp{Id: 7, Name: "laptop"}, nil},
		{"project key", "Bearer bcn_k3vqzbxr", &domain.AuditMcp{Id: 12, Name: "checkout-service"}, new(uint64(12))},
		{"access token", "Bearer eyJhbGci", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authorization := &stubAuthorization{err: domain.ErrForbidden}
			e := echo.New()
			e.HTTPErrorHandler = handlers.ErrorHandler
			e.Use(AuthMiddleware(&stubAuthService{}, nil, ""))
			RegisterRoutes(e, port.Services{AuthorizationService: authorization}, "X-API-Version", handlers.OAuthServer{})

			callMcpTool(t, e, tt.authorization, "get_flag", map[string]any{"project_key": "checkout", "environment_id": 9, "flag_id": 7})

			if len(authorization.contexts) != 1 {
				t.Fatalf("guard ran %d times, want once for the tool's route", len(authorization.contexts))
			}
			ctx := authorization.contexts[0]
			if called := domain.McpFrom(ctx); !reflect.DeepEqual(called, tt.mcp) {
				t.Fatalf("mcp = %+v, want %+v", called, tt.mcp)
			}
			if apiKeyId := domain.ApiKeyIdFrom(ctx); !reflect.DeepEqual(apiKeyId, tt.apiKeyId) {
				t.Fatalf("audit key = %v, want %v", apiKeyId, tt.apiKeyId)
			}
		})
	}
}
