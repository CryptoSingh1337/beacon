package handlers

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubMembers struct {
	err                          error
	called                       bool
	members                      []domain.Member
	list                         domain.ListMembersQuery
	updateRole                   domain.UpdateMemberRoleCommand
	remove                       domain.RemoveMemberCommand
	addPermissions               domain.AddMemberPermissionsCommand
	removePermissions            domain.RemoveMemberPermissionsCommand
	setEnvironmentRole           domain.SetMemberEnvironmentRoleCommand
	removeEnvironmentRole        domain.RemoveMemberEnvironmentRoleCommand
	addEnvironmentPermissions    domain.AddMemberEnvironmentPermissionsCommand
	removeEnvironmentPermissions domain.RemoveMemberEnvironmentPermissionsCommand
}

var bob = domain.Member{
	UserId:    9,
	Name:      "Bob",
	Email:     "bob@example.com",
	Image:     "https://example.com/bob.png",
	Role:      domain.EditorRole,
	Overrides: []domain.PermissionOverride{{PermissionId: 6, Permission: domain.EnvironmentDelete, Effect: domain.DENY}},
	Environments: []domain.MemberEnvironment{
		{EnvironmentId: 4, Role: new(domain.ViewerRole), Overrides: []domain.PermissionOverride{}},
		{EnvironmentId: 11, Overrides: []domain.PermissionOverride{{PermissionId: 5, Permission: domain.EnvironmentUpdate, Effect: domain.ALLOW}}},
	},
	JoinedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
}

func (s *stubMembers) ListMembers(_ context.Context, query domain.ListMembersQuery) ([]domain.Member, error) {
	s.called, s.list = true, query
	return s.members, s.err
}

func (s *stubMembers) UpdateMemberRole(_ context.Context, command domain.UpdateMemberRoleCommand) (domain.Member, error) {
	s.called, s.updateRole = true, command
	return bob, s.err
}

func (s *stubMembers) RemoveMember(_ context.Context, command domain.RemoveMemberCommand) error {
	s.called, s.remove = true, command
	return s.err
}

func (s *stubMembers) AddMemberPermissions(_ context.Context, command domain.AddMemberPermissionsCommand) (domain.Member, error) {
	s.called, s.addPermissions = true, command
	return bob, s.err
}

func (s *stubMembers) RemoveMemberPermissions(_ context.Context, command domain.RemoveMemberPermissionsCommand) (domain.Member, error) {
	s.called, s.removePermissions = true, command
	return bob, s.err
}

func (s *stubMembers) SetMemberEnvironmentRole(_ context.Context, command domain.SetMemberEnvironmentRoleCommand) (domain.Member, error) {
	s.called, s.setEnvironmentRole = true, command
	return bob, s.err
}

func (s *stubMembers) RemoveMemberEnvironmentRole(_ context.Context, command domain.RemoveMemberEnvironmentRoleCommand) (domain.Member, error) {
	s.called, s.removeEnvironmentRole = true, command
	return bob, s.err
}

func (s *stubMembers) AddMemberEnvironmentPermissions(_ context.Context, command domain.AddMemberEnvironmentPermissionsCommand) (domain.Member, error) {
	s.called, s.addEnvironmentPermissions = true, command
	return bob, s.err
}

func (s *stubMembers) RemoveMemberEnvironmentPermissions(_ context.Context, command domain.RemoveMemberEnvironmentPermissionsCommand) (domain.Member, error) {
	s.called, s.removeEnvironmentPermissions = true, command
	return bob, s.err
}

func serveMembers[T any](t *testing.T, members *stubMembers, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewMemberHandler(members)
	e := echo.New()
	e.GET("/projects/:projectKey/members", h.List, signedIn, inProject)
	e.PUT("/projects/:projectKey/members/:userId", h.UpdateRole, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/:userId", h.Remove, signedIn, inProject)
	e.POST("/projects/:projectKey/members/:userId/permissions", h.AddPermissions, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/:userId/permissions", h.RemovePermissions, signedIn, inProject)
	e.PUT("/projects/:projectKey/members/:userId/environments/:environmentId", h.SetEnvironmentRole, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/:userId/environments/:environmentId", h.RemoveEnvironmentRole, signedIn, inProject)
	e.POST("/projects/:projectKey/members/:userId/environments/:environmentId/permissions", h.AddEnvironmentPermissions, signedIn, inProject)
	e.DELETE("/projects/:projectKey/members/:userId/environments/:environmentId/permissions", h.RemoveEnvironmentPermissions, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkBob(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"user_id":   float64(9),
		"name":      "Bob",
		"email":     "bob@example.com",
		"image":     "https://example.com/bob.png",
		"role":      domain.EditorRole,
		"overrides": []any{map[string]any{"permission_id": float64(6), "permission": domain.EnvironmentDelete, "effect": "DENY"}},
		"environments": []any{
			map[string]any{"environment_id": float64(4), "role": domain.ViewerRole, "overrides": []any{}},
			map[string]any{"environment_id": float64(11), "role": nil, "overrides": []any{
				map[string]any{"permission_id": float64(5), "permission": domain.EnvironmentUpdate, "effect": "ALLOW"},
			}},
		},
		"joined_at": "2026-10-20T00:00:00Z",
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListMembers(t *testing.T) {
	members := &stubMembers{members: []domain.Member{bob, {UserId: 3, Name: "Alice", Role: domain.OwnerRole}}}
	status, _, res := serveMembers[[]map[string]any](t, members, http.MethodGet, "/projects/checkout/members", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.list != (domain.ListMembersQuery{ProjectId: 5}) {
		t.Fatalf("query = %+v", members.list)
	}
	if len(res.Data) != 2 {
		t.Fatalf("data = %v, want two members", res.Data)
	}
	checkBob(t, res.Data[0])
	if res.Data[1]["user_id"] != float64(3) || !reflect.DeepEqual(res.Data[1]["overrides"], []any{}) || !reflect.DeepEqual(res.Data[1]["environments"], []any{}) {
		t.Fatalf("second member = %v, want user 3 with no overrides or environments", res.Data[1])
	}

	_, body, _ := serveMembers[any](t, &stubMembers{}, http.MethodGet, "/projects/checkout/members", "")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("body = %s, want an empty data array", body)
	}
}

func TestUpdateMemberRole(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodPut, "/projects/checkout/members/9", `{"role": "EDITOR"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.updateRole != (domain.UpdateMemberRoleCommand{UserId: 1, ProjectId: 5, MemberId: 9, Role: "EDITOR"}) {
		t.Fatalf("command = %+v", members.updateRole)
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

func TestAddMemberPermissions(t *testing.T) {
	members := &stubMembers{}
	body := `{"overrides": [{"permission_id": 6, "effect": "DENY"}, {"permission_id": 4, "effect": "ALLOW"}]}`
	status, _, res := serveMembers[map[string]any](t, members, http.MethodPost, "/projects/checkout/members/9/permissions", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.AddMemberPermissionsCommand{UserId: 1, ProjectId: 5, MemberId: 9, Overrides: []domain.PermissionOverride{
		{PermissionId: 6, Effect: domain.DENY},
		{PermissionId: 4, Effect: domain.ALLOW},
	}}
	if !reflect.DeepEqual(members.addPermissions, want) {
		t.Fatalf("command = %+v, want %+v", members.addPermissions, want)
	}
	checkBob(t, res.Data)
}

func TestRemoveMemberPermissions(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodDelete, "/projects/checkout/members/9/permissions?permission_ids=6&permission_ids=4", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	command := members.removePermissions
	if command.UserId != 1 || command.ProjectId != 5 || command.MemberId != 9 || !slices.Equal(command.PermissionIds, []uint64{6, 4}) {
		t.Fatalf("command = %+v", command)
	}
	checkBob(t, res.Data)
}

func TestSetMemberEnvironmentRole(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodPut, "/projects/checkout/members/9/environments/4", `{"role": "VIEWER"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.setEnvironmentRole != (domain.SetMemberEnvironmentRoleCommand{UserId: 1, ProjectId: 5, MemberId: 9, EnvironmentId: 4, Role: "VIEWER"}) {
		t.Fatalf("command = %+v", members.setEnvironmentRole)
	}
	checkBob(t, res.Data)
}

func TestRemoveMemberEnvironmentRole(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodDelete, "/projects/checkout/members/9/environments/4", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.removeEnvironmentRole != (domain.RemoveMemberEnvironmentRoleCommand{UserId: 1, ProjectId: 5, MemberId: 9, EnvironmentId: 4}) {
		t.Fatalf("command = %+v", members.removeEnvironmentRole)
	}
	checkBob(t, res.Data)
}

func TestAddMemberEnvironmentPermissions(t *testing.T) {
	members := &stubMembers{}
	body := `{"overrides": [{"permission_id": 5, "effect": "ALLOW"}, {"permission_id": 6, "effect": "DENY"}]}`
	status, _, res := serveMembers[map[string]any](t, members, http.MethodPost, "/projects/checkout/members/9/environments/4/permissions", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.AddMemberEnvironmentPermissionsCommand{UserId: 1, ProjectId: 5, MemberId: 9, EnvironmentId: 4, Overrides: []domain.PermissionOverride{
		{PermissionId: 5, Effect: domain.ALLOW},
		{PermissionId: 6, Effect: domain.DENY},
	}}
	if !reflect.DeepEqual(members.addEnvironmentPermissions, want) {
		t.Fatalf("command = %+v, want %+v", members.addEnvironmentPermissions, want)
	}
	checkBob(t, res.Data)
}

func TestRemoveMemberEnvironmentPermissions(t *testing.T) {
	members := &stubMembers{}
	status, _, res := serveMembers[map[string]any](t, members, http.MethodDelete, "/projects/checkout/members/9/environments/4/permissions?permission_ids=6&permission_ids=5", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	command := members.removeEnvironmentPermissions
	if command.UserId != 1 || command.ProjectId != 5 || command.MemberId != 9 || command.EnvironmentId != 4 || !slices.Equal(command.PermissionIds, []uint64{6, 5}) {
		t.Fatalf("command = %+v", command)
	}
	checkBob(t, res.Data)
}

func TestMembers_Error(t *testing.T) {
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
		{"update invalid user id", http.MethodPut, "/projects/checkout/members/abc", `{"role": "EDITOR"}`, nil, http.StatusBadRequest, "invalid userId", false},
		{"update malformed json", http.MethodPut, "/projects/checkout/members/9", `{"role": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"update missing role", http.MethodPut, "/projects/checkout/members/9", `{}`, nil, http.StatusBadRequest, "role is required", false},
		{"update last owner", http.MethodPut, "/projects/checkout/members/9", `{"role": "EDITOR"}`, domain.ErrLastOwner, http.StatusConflict, domain.ErrLastOwner.Error(), true},
		{"update not a member", http.MethodPut, "/projects/checkout/members/9", `{"role": "EDITOR"}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"remove invalid user id", http.MethodDelete, "/projects/checkout/members/0", "", nil, http.StatusBadRequest, "invalid userId", false},
		{"remove last owner", http.MethodDelete, "/projects/checkout/members/9", "", domain.ErrLastOwner, http.StatusConflict, domain.ErrLastOwner.Error(), true},
		{"add malformed json", http.MethodPost, "/projects/checkout/members/9/permissions", `{"overrides": [`, nil, http.StatusBadRequest, "invalid request body", false},
		{"add missing overrides", http.MethodPost, "/projects/checkout/members/9/permissions", `{"overrides": []}`, nil, http.StatusBadRequest, "overrides is required", false},
		{"add invalid input", http.MethodPost, "/projects/checkout/members/9/permissions", `{"overrides": [{"permission_id": 99, "effect": "ALLOW"}]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"remove permissions missing ids", http.MethodDelete, "/projects/checkout/members/9/permissions", "", nil, http.StatusBadRequest, "permission_ids is required", false},
		{"remove permissions invalid ids", http.MethodDelete, "/projects/checkout/members/9/permissions?permission_ids=abc", "", nil, http.StatusBadRequest, "invalid permission_ids", false},
		{"remove permissions not a member", http.MethodDelete, "/projects/checkout/members/9/permissions?permission_ids=6", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"set environment role invalid environment id", http.MethodPut, "/projects/checkout/members/9/environments/abc", `{"role": "VIEWER"}`, nil, http.StatusBadRequest, "invalid environmentId", false},
		{"set environment role invalid user id", http.MethodPut, "/projects/checkout/members/abc/environments/4", `{"role": "VIEWER"}`, nil, http.StatusBadRequest, "invalid userId", false},
		{"set environment role malformed json", http.MethodPut, "/projects/checkout/members/9/environments/4", `{"role": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"set environment role missing role", http.MethodPut, "/projects/checkout/members/9/environments/4", `{}`, nil, http.StatusBadRequest, "role is required", false},
		{"set environment role invalid input", http.MethodPut, "/projects/checkout/members/9/environments/4", `{"role": "OWNER"}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"set environment role unknown environment", http.MethodPut, "/projects/checkout/members/9/environments/4", `{"role": "VIEWER"}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"remove environment role invalid environment id", http.MethodDelete, "/projects/checkout/members/9/environments/0", "", nil, http.StatusBadRequest, "invalid environmentId", false},
		{"remove environment role not a member", http.MethodDelete, "/projects/checkout/members/9/environments/4", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"add environment permissions malformed json", http.MethodPost, "/projects/checkout/members/9/environments/4/permissions", `{"overrides": [`, nil, http.StatusBadRequest, "invalid request body", false},
		{"add environment permissions missing overrides", http.MethodPost, "/projects/checkout/members/9/environments/4/permissions", `{"overrides": []}`, nil, http.StatusBadRequest, "overrides is required", false},
		{"add environment permissions invalid input", http.MethodPost, "/projects/checkout/members/9/environments/4/permissions", `{"overrides": [{"permission_id": 1, "effect": "ALLOW"}]}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"remove environment permissions missing ids", http.MethodDelete, "/projects/checkout/members/9/environments/4/permissions", "", nil, http.StatusBadRequest, "permission_ids is required", false},
		{"remove environment permissions invalid ids", http.MethodDelete, "/projects/checkout/members/9/environments/4/permissions?permission_ids=abc", "", nil, http.StatusBadRequest, "invalid permission_ids", false},
		{"remove environment permissions unknown environment", http.MethodDelete, "/projects/checkout/members/9/environments/4/permissions?permission_ids=6", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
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
