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

var ownerAccess = domain.Access{ProjectId: 5, ProjectKey: "checkout", Owner: true, Roles: []string{domain.OwnerRole}}

func withAccess(access domain.Access) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("access", access)
			return next(c)
		}
	}
}

func jsonRequest(method string, path string, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return req
}

type page struct {
	Items      []map[string]any `json:"items"`
	NextCursor *uint64          `json:"next_cursor"`
}

func TestLists_Page(t *testing.T) {
	routes := []struct {
		path  string
		serve func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest)
	}{
		{"/projects", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubProjects{}
			status, _, res := serveProjects[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/organizations/acme/projects", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubProjects{}
			status, _, res := serveProjects[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.listIn.Page
		}},
		{"/organizations", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubOrganizations{}
			status, _, res := serveOrganizations[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/organizations/acme/members", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubOrganizationMembers{}
			status, _, res := serveOrganizationMembers[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/organizations/acme/invitations", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubOrganizationInvitations{}
			status, _, res := serveOrganizationInvitations[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/environments", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubEnvironments{}
			status, _, res := serveEnvironments[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/environments/4/flags", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubFlags{}
			status, _, res := serveFlags[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/environments/4/flags/9/versions", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubFlags{}
			status, _, res := serveFlags[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.history.Page
		}},
		{"/projects/checkout/invitations", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubInvitations{}
			status, _, res := serveInvitations[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/members", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubMembers{}
			status, _, res := serveMembers[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/roles", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubRoles{}
			status, _, res := serveRoles[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/invitations/roles", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubInvitations{}
			status, _, res := serveInvitations[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.listRoles.Page
		}},
		{"/projects/checkout/policies", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubPolicies{}
			status, _, res := servePolicies[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/attributes", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubContextAttributes{}
			status, _, res := serveContextAttributes[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/attributes/9/flags", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubContextAttributes{}
			status, _, res := serveContextAttributes[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.listFlags.Page
		}},
		{"/projects/checkout/api-keys", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubApiKeys{}
			status, _, res := serveApiKeys[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/me/api-keys", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubUserApiKeys{}
			status, _, res := serveUserApiKeys[any](t, s, http.MethodGet, path, "")
			return status, res, s.called, s.list.Page
		}},
		{"/projects/checkout/audit-log", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubAudit{}
			status, _, res := serveAudit[any](t, s, http.MethodGet, path)
			return status, res, s.called, s.list.Page
		}},
		{"/organizations/acme/audit-log", func(t *testing.T, path string) (int, result[any], bool, domain.PageRequest) {
			s := &stubAudit{}
			status, _, res := serveAudit[any](t, s, http.MethodGet, path)
			return status, res, s.called, s.org.Page
		}},
	}
	invalid := map[string]string{
		"limit=0":                    "invalid input: limit must be between 1 and 100",
		"limit=101":                  "invalid input: limit must be between 1 and 100",
		"limit=x":                    "invalid cursor or limit",
		"cursor=-1":                  "invalid cursor or limit",
		"cursor=9223372036854775808": "invalid input: cursor must be at most 9223372036854775807",
	}
	for _, route := range routes {
		t.Run(route.path, func(t *testing.T) {
			status, res, _, page := route.serve(t, route.path+"?cursor=7&limit=20")
			if status != http.StatusOK || page != (domain.PageRequest{Cursor: 7, Limit: 20}) {
				t.Fatalf("status = %d, page = %+v (error: %+v)", status, page, res.Error)
			}
			for query, message := range invalid {
				status, res, called, _ := route.serve(t, route.path+"?"+query)
				if status != http.StatusBadRequest || called || res.Error == nil || res.Error.Message != message {
					t.Fatalf("%s: status = %d, called = %v, error = %+v, want 400 %q", query, status, called, res.Error, message)
				}
			}
		})
	}
}
