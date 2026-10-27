package handlers

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubOrganizationMembers struct {
	err     error
	called  bool
	members []domain.OrganizationMemberWithUser
	list    domain.ListOrganizationMembersQuery
	setRole domain.SetOrganizationMemberRoleCommand
	remove  domain.RemoveOrganizationMemberCommand
	leave   domain.LeaveOrganizationCommand
}

func (s *stubOrganizationMembers) ListOrganizationMembers(_ context.Context, query domain.ListOrganizationMembersQuery) (domain.Page[domain.OrganizationMemberWithUser], error) {
	s.called, s.list = true, query
	return domain.Page[domain.OrganizationMemberWithUser]{Items: s.members}, s.err
}

func (s *stubOrganizationMembers) SetOrganizationMemberRole(_ context.Context, command domain.SetOrganizationMemberRoleCommand) (domain.OrganizationMemberWithUser, error) {
	s.called, s.setRole = true, command
	if s.err != nil {
		return domain.OrganizationMemberWithUser{}, s.err
	}
	return domain.OrganizationMemberWithUser{UserId: command.MemberId, Name: "Bob", Email: "bob@example.com", Role: command.Role, JoinedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func (s *stubOrganizationMembers) RemoveOrganizationMember(_ context.Context, command domain.RemoveOrganizationMemberCommand) error {
	s.called, s.remove = true, command
	return s.err
}

func (s *stubOrganizationMembers) LeaveOrganization(_ context.Context, command domain.LeaveOrganizationCommand) error {
	s.called, s.leave = true, command
	return s.err
}

func serveOrganizationMembers[T any](t *testing.T, members *stubOrganizationMembers, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewOrganizationMemberHandler(members)
	e := echo.New()
	e.GET("/organizations/:orgKey/members", h.List, signedIn, inOrganization)
	e.PUT("/organizations/:orgKey/members/:userId", h.SetRole, signedIn, inOrganization)
	e.DELETE("/organizations/:orgKey/members/:userId", h.Remove, signedIn, inOrganization)
	e.DELETE("/organizations/:orgKey/members/me", h.Leave, signedIn, inOrganization)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestListOrganizationMembers(t *testing.T) {
	members := &stubOrganizationMembers{members: []domain.OrganizationMemberWithUser{
		{UserId: 1, Name: "Alice", Role: domain.OWNER},
		{UserId: 9, Name: "Bob", Role: domain.MEMBER},
	}}
	status, _, res := serveOrganizationMembers[page](t, members, http.MethodGet, "/organizations/acme/members", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.list != (domain.ListOrganizationMembersQuery{OrganizationId: 4, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", members.list)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["user_id"] != float64(1) || res.Data.Items[0]["role"] != "OWNER" || res.Data.Items[1]["name"] != "Bob" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestSetOrganizationMemberRole(t *testing.T) {
	members := &stubOrganizationMembers{}
	status, _, res := serveOrganizationMembers[map[string]any](t, members, http.MethodPut, "/organizations/acme/members/9", `{"role": "ADMIN"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.SetOrganizationMemberRoleCommand{UserId: 1, OrganizationId: 4, MemberId: 9, Role: domain.ADMIN}
	if members.setRole != want {
		t.Fatalf("command = %+v, want %+v", members.setRole, want)
	}
	if res.Data["user_id"] != float64(9) || res.Data["role"] != "ADMIN" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestRemoveOrganizationMember(t *testing.T) {
	members := &stubOrganizationMembers{}
	status, _, res := serveOrganizationMembers[any](t, members, http.MethodDelete, "/organizations/acme/members/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.remove != (domain.RemoveOrganizationMemberCommand{UserId: 1, OrganizationId: 4, MemberId: 9}) {
		t.Fatalf("command = %+v", members.remove)
	}
}

func TestLeaveOrganization(t *testing.T) {
	members := &stubOrganizationMembers{}
	status, _, res := serveOrganizationMembers[any](t, members, http.MethodDelete, "/organizations/acme/members/me", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if members.leave != (domain.LeaveOrganizationCommand{UserId: 1, OrganizationId: 4}) {
		t.Fatalf("command = %+v", members.leave)
	}
}

func TestOrganizationMembers_Error(t *testing.T) {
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
		{"set role missing role", http.MethodPut, "/organizations/acme/members/9", `{}`, nil, http.StatusBadRequest, "role is required", false},
		{"set role non-numeric id", http.MethodPut, "/organizations/acme/members/x", `{"role": "ADMIN"}`, nil, http.StatusBadRequest, "invalid userId", false},
		{"set role last owner", http.MethodPut, "/organizations/acme/members/9", `{"role": "ADMIN"}`, domain.ErrLastOrganizationOwner, http.StatusConflict, domain.ErrLastOrganizationOwner.Error(), true},
		{"leave as the last owner", http.MethodDelete, "/organizations/acme/members/me", "", domain.ErrLastOrganizationOwner, http.StatusConflict, domain.ErrLastOrganizationOwner.Error(), true},
		{"remove a non-member", http.MethodDelete, "/organizations/acme/members/9", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members := &stubOrganizationMembers{err: tt.err}
			status, _, res := serveOrganizationMembers[any](t, members, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if members.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", members.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
		})
	}
}
