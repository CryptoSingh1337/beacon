package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubMembers struct {
	err          error
	called       bool
	members      []domain.Member
	list         domain.ListMembersQuery
	setRoles     domain.SetMemberRolesCommand
	setPolicy    domain.SetMemberPolicyCommand
	removePolicy domain.RemoveMemberPolicyCommand
	remove       domain.RemoveMemberCommand
	leave        domain.LeaveProjectCommand
}

var bobPolicy = domain.PolicyDocument{Schema: domain.PolicySchema, Statements: []domain.Statement{
	{Effect: domain.DENY, Actions: []string{domain.FlagUpdate}, Resources: []string{"project/*/environment/production"}},
}}

var bob = domain.Member{
	UserId:   9,
	Name:     "Bob",
	Email:    "bob@example.com",
	Image:    "https://example.com/bob.png",
	Roles:    []domain.RoleRef{{Id: 2, Name: domain.EditorRole}, {Id: 21, Name: "Release manager"}},
	Policy:   &bobPolicy,
	Version:  4,
	JoinedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
}

func (s *stubMembers) ListMembers(_ context.Context, query domain.ListMembersQuery) (domain.Page[domain.Member], error) {
	s.called, s.list = true, query
	return domain.Page[domain.Member]{Items: s.members}, s.err
}

func (s *stubMembers) SetMemberRoles(_ context.Context, command domain.SetMemberRolesCommand) (domain.Member, error) {
	s.called, s.setRoles = true, command
	return bob, s.err
}

func (s *stubMembers) SetMemberPolicy(_ context.Context, command domain.SetMemberPolicyCommand) (domain.Member, error) {
	s.called, s.setPolicy = true, command
	return bob, s.err
}

func (s *stubMembers) RemoveMemberPolicy(_ context.Context, command domain.RemoveMemberPolicyCommand) (domain.Member, error) {
	s.called, s.removePolicy = true, command
	return bob, s.err
}

func (s *stubMembers) RemoveMember(_ context.Context, command domain.RemoveMemberCommand) error {
	s.called, s.remove = true, command
	return s.err
}

func (s *stubMembers) LeaveProject(_ context.Context, command domain.LeaveProjectCommand) error {
	s.called, s.leave = true, command
	return s.err
}

func serveMembers[T any](t *testing.T, members *stubMembers, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewMemberHandler(members)
	e := echo.New()
	e.GET("/projects/:projectKey/members", h.List, signedIn, inProject)
	e.PUT("/projects/:projectKey/members/:userId/roles", h.SetRoles, signedIn, inProject)
	e.PUT("/projects/:projectKey/members/:userId/policy", h.SetPolicy, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/:userId/policy", h.RemovePolicy, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/:userId", h.Remove, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/me", h.Leave, signedIn)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkBob(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"user_id": float64(9),
		"name":    "Bob",
		"email":   "bob@example.com",
		"image":   "https://example.com/bob.png",
		"roles": []any{
			map[string]any{"id": float64(2), "name": domain.EditorRole},
			map[string]any{"id": float64(21), "name": "Release manager"},
		},
		"policy": map[string]any{
			"schema": "v1",
			"statements": []any{
				map[string]any{"effect": "DENY", "actions": []any{domain.FlagUpdate}, "resources": []any{"project/*/environment/production"}},
			},
		},
		"version":   float64(4),
		"joined_at": "2026-10-20T00:00:00Z",
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListMembers(t *testing.T) {
	members := &stubMembers{members: []domain.Member{bob, {UserId: 3, Name: "Alice", Roles: []domain.RoleRef{{Id: 1, Name: domain.OwnerRole}}}}}
	status, _, res := serveMembers[page](t, members, http.MethodGet, "/projects/checkout/members", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.list != (domain.ListMembersQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", members.list)
	}
	if len(res.Data.Items) != 2 {
		t.Fatalf("data = %v, want two members", res.Data)
	}
	checkBob(t, res.Data.Items[0])
	wantRoles := []any{map[string]any{"id": float64(1), "name": domain.OwnerRole}}
	if res.Data.Items[1]["user_id"] != float64(3) || !reflect.DeepEqual(res.Data.Items[1]["roles"], wantRoles) || res.Data.Items[1]["policy"] != nil {
		t.Fatalf("second member = %v, want user 3 as OWNER with no policy", res.Data.Items[1])
	}

	_, body, _ := serveMembers[any](t, &stubMembers{}, http.MethodGet, "/projects/checkout/members", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestSetMemberRoles(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": [2, 21]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.SetMemberRolesCommand{UserId: 1, ProjectId: 5, MemberId: 9, Version: 3, RoleIds: []uint64{2, 21}}
	if !reflect.DeepEqual(members.setRoles, want) {
		t.Fatalf("command = %+v, want %+v", members.setRoles, want)
	}
	checkBob(t, res.Data)
}

func TestSetMemberPolicy(t *testing.T) {
	members := &stubMembers{}
	body := `{"version": 3, "document": {"schema": "v1", "statements": [{"effect": "DENY", "actions": ["flag:update"], "resources": ["project/*/environment/production"]}]}}`
	status, _, res := serveMembers[map[string]any](t, members, http.MethodPut, "/projects/checkout/members/9/policy", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.SetMemberPolicyCommand{UserId: 1, ProjectId: 5, ProjectKey: "checkout", MemberId: 9, Version: 3, Document: bobPolicy}
	if !reflect.DeepEqual(members.setPolicy, want) {
		t.Fatalf("command = %+v, want %+v", members.setPolicy, want)
	}
	checkBob(t, res.Data)
}

func TestRemoveMemberPolicy(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodDelete, "/projects/checkout/members/9/policy", `{"version": 3}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.removePolicy != (domain.RemoveMemberPolicyCommand{UserId: 1, ProjectId: 5, MemberId: 9, Version: 3}) {
		t.Fatalf("command = %+v", members.removePolicy)
	}
	checkBob(t, res.Data)
}

func TestRemoveMember(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodDelete, "/projects/checkout/members/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.remove != (domain.RemoveMemberCommand{UserId: 1, ProjectId: 5, MemberId: 9}) {
		t.Fatalf("command = %+v", members.remove)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestRemoveMember_WithAnApiKey(t *testing.T) {
	members := &stubMembers{}
	h := NewMemberHandler(members)
	e := echo.New()
	withApiKey := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("user", domain.AuthenticatedApiKey{Id: 12, ProjectId: 5, ProjectKey: "checkout", CreatedBy: 3})
			return next(c)
		}
	}
	e.DELETE("/projects/:projectKey/members/:userId", h.Remove, withApiKey, inProject)

	status, _, res := serve[map[string]any](t, e, jsonRequest(http.MethodDelete, "/projects/checkout/members/9", ""))
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.remove != (domain.RemoveMemberCommand{UserId: 3, ProjectId: 5, MemberId: 9, ByApiKey: true}) {
		t.Fatalf("command = %+v, want the key's creator and ByApiKey", members.remove)
	}
}

func TestLeaveProject(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodDelete, "/projects/checkout/members/me", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.leave != (domain.LeaveProjectCommand{UserId: 1, ProjectKey: "checkout"}) {
		t.Fatalf("command = %+v", members.leave)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestMembers_Error(t *testing.T) {
	document := `{"version": 3, "document": {"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["*"], "resources": ["*"]}]}}`
	ownerOnly := fmt.Errorf("%w: only owners can remove an owner", domain.ErrForbidden)
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"list unexpected error", http.MethodGet, "/projects/checkout/members", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"roles invalid user id", http.MethodPut, "/projects/checkout/members/abc/roles", `{"role_ids": [2]}`, nil, http.StatusBadRequest, "invalid userId", false},
		{"roles malformed json", http.MethodPut, "/projects/checkout/members/9/roles", `{"role_ids": [`, nil, http.StatusBadRequest, "invalid request body", false},
		{"roles missing", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3}`, nil, http.StatusBadRequest, "version and role_ids are required", false},
		{"roles empty", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": []}`, nil, http.StatusBadRequest, "version and role_ids are required", false},
		{"roles missing version", http.MethodPut, "/projects/checkout/members/9/roles", `{"role_ids": [2]}`, nil, http.StatusBadRequest, "version and role_ids are required", false},
		{"roles id over BIGINT", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": [2, 9223372036854775808]}`, nil, http.StatusBadRequest, "invalid role_ids", false},
		{"roles unknown role", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": [99]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"roles last owner", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": [2]}`, domain.ErrLastOwner, http.StatusConflict, domain.ErrLastOwner.Error(), true},
		{"roles not a member", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": [2]}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"roles stale version", http.MethodPut, "/projects/checkout/members/9/roles", `{"version": 3, "role_ids": [2]}`, domain.ErrMemberChanged, http.StatusConflict, domain.ErrMemberChanged.Error(), true},
		{"policy invalid user id", http.MethodPut, "/projects/checkout/members/0/policy", document, nil, http.StatusBadRequest, "invalid userId", false},
		{"policy malformed json", http.MethodPut, "/projects/checkout/members/9/policy", `{"document": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"policy missing document", http.MethodPut, "/projects/checkout/members/9/policy", `{"version": 3}`, nil, http.StatusBadRequest, "version and document are required", false},
		{"policy missing version", http.MethodPut, "/projects/checkout/members/9/policy", `{"document": {"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["*"], "resources": ["*"]}]}}`, nil, http.StatusBadRequest, "version and document are required", false},
		{"policy unknown key", http.MethodPut, "/projects/checkout/members/9/policy", `{"version": 3, "document": {"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["*"], "notResources": ["*"]}]}}`, nil, http.StatusBadRequest, `invalid document: json: unknown field "notResources"`, false},
		{"policy invalid input", http.MethodPut, "/projects/checkout/members/9/policy", document, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"policy not a member", http.MethodPut, "/projects/checkout/members/9/policy", document, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"policy stale version", http.MethodPut, "/projects/checkout/members/9/policy", document, domain.ErrMemberChanged, http.StatusConflict, domain.ErrMemberChanged.Error(), true},
		{"remove policy invalid user id", http.MethodDelete, "/projects/checkout/members/abc/policy", `{"version": 3}`, nil, http.StatusBadRequest, "invalid userId", false},
		{"remove policy malformed json", http.MethodDelete, "/projects/checkout/members/9/policy", `{"version": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"remove policy no body", http.MethodDelete, "/projects/checkout/members/9/policy", "", nil, http.StatusBadRequest, "version is required", false},
		{"remove policy missing version", http.MethodDelete, "/projects/checkout/members/9/policy", `{}`, nil, http.StatusBadRequest, "version is required", false},
		{"remove policy not a member", http.MethodDelete, "/projects/checkout/members/9/policy", `{"version": 3}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"remove policy stale version", http.MethodDelete, "/projects/checkout/members/9/policy", `{"version": 3}`, domain.ErrMemberChanged, http.StatusConflict, domain.ErrMemberChanged.Error(), true},
		{"remove invalid user id", http.MethodDelete, "/projects/checkout/members/0", "", nil, http.StatusBadRequest, "invalid userId", false},
		{"remove last owner", http.MethodDelete, "/projects/checkout/members/9", "", domain.ErrLastOwner, http.StatusConflict, domain.ErrLastOwner.Error(), true},
		{"remove an owner as a non-owner", http.MethodDelete, "/projects/checkout/members/9", "", ownerOnly, http.StatusForbidden, ownerOnly.Error(), true},
		{"leave as the last owner", http.MethodDelete, "/projects/checkout/members/me", "", domain.ErrLastOwner, http.StatusConflict, domain.ErrLastOwner.Error(), true},
		{"leave as a non-member", http.MethodDelete, "/projects/checkout/members/me", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members := &stubMembers{err: tt.err}
			status, _, res := serveMembers[any](t, members, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if members.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", members.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
			if res.Data != nil {
				t.Fatalf("data = %v, want null", res.Data)
			}
		})
	}
}
