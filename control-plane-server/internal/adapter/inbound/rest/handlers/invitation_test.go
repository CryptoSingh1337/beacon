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

type stubInvitations struct {
	err         error
	emailFailed bool
	called      bool
	invitations []domain.PendingInvitation
	roles       []domain.RoleWithPolicies
	invite      domain.InviteMemberCommand
	list        domain.ListInvitationsQuery
	listRoles   domain.ListInvitationRolesQuery
	revoke      domain.RevokeInvitationCommand
	accept      domain.AcceptInvitationCommand
}

func (s *stubInvitations) InviteMember(_ context.Context, command domain.InviteMemberCommand) (domain.PendingInvitation, bool, error) {
	s.called, s.invite = true, command
	if s.err != nil {
		return domain.PendingInvitation{}, false, s.err
	}
	invitation := domain.PendingInvitation{
		Id:        7,
		ProjectId: command.Access.ProjectId,
		Email:     command.Email,
		RoleId:    command.RoleId,
		Role:      domain.EditorRole,
		InvitedBy: "Alice",
		ExpiresAt: time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC),
		CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}
	return invitation, !s.emailFailed, nil
}

func (s *stubInvitations) ListInvitations(_ context.Context, query domain.ListInvitationsQuery) (domain.Page[domain.PendingInvitation], error) {
	s.called, s.list = true, query
	return domain.Page[domain.PendingInvitation]{Items: s.invitations}, s.err
}

func (s *stubInvitations) ListInvitationRoles(_ context.Context, query domain.ListInvitationRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	s.called, s.listRoles = true, query
	return domain.Page[domain.RoleWithPolicies]{Items: s.roles}, s.err
}

func (s *stubInvitations) RevokeInvitation(_ context.Context, command domain.RevokeInvitationCommand) error {
	s.called, s.revoke = true, command
	return s.err
}

func (s *stubInvitations) AcceptInvitation(_ context.Context, command domain.AcceptInvitationCommand) (domain.Project, error) {
	s.called, s.accept = true, command
	if s.err != nil {
		return domain.Project{}, s.err
	}
	return domain.Project{Id: 5, Key: "checkout", Name: "Checkout"}, nil
}

var inviterAccess = domain.Access{ProjectId: 5, ProjectKey: "checkout", Roles: []string{domain.EditorRole}, Documents: []domain.PolicyDocument{editorAccess}}

func serveInvitations[T any](t *testing.T, invitations *stubInvitations, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewInvitationHandler(invitations)
	e := echo.New()
	e.POST("/projects/:projectKey/invitations", h.Create, signedIn, withAccess(inviterAccess))
	e.GET("/projects/:projectKey/invitations", h.List, signedIn, inProject)
	e.GET("/projects/:projectKey/invitations/roles", h.ListRoles, withAccess(inviterAccess))
	e.DELETE("/projects/:projectKey/invitations/:invitationId", h.Delete, signedIn, inProject)
	e.POST("/accept-invitation", h.Accept, signedIn)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateInvitation(t *testing.T) {
	tests := []struct {
		name        string
		emailFailed bool
	}{
		{"email sent", false},
		{"email failed", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invitations := &stubInvitations{emailFailed: tt.emailFailed}
			status, _, res := serveInvitations[map[string]any](t, invitations, http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 2}`)
			if status != http.StatusCreated {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
			}
			want := domain.InviteMemberCommand{UserId: 1, Access: inviterAccess, Email: "bob@example.com", RoleId: 2}
			if !reflect.DeepEqual(invitations.invite, want) {
				t.Fatalf("command = %+v, want %+v", invitations.invite, want)
			}
			if res.Data["id"] != float64(7) || res.Data["email"] != "bob@example.com" || res.Data["role_id"] != float64(2) || res.Data["role"] != domain.EditorRole || res.Data["invited_by"] != "Alice" {
				t.Fatalf("data = %v", res.Data)
			}
			if res.Data["email_sent"] != !tt.emailFailed {
				t.Fatalf("email_sent = %v, want %v", res.Data["email_sent"], !tt.emailFailed)
			}
			if _, ok := res.Data["token"]; ok {
				t.Fatalf("data = %v, want no token", res.Data)
			}
		})
	}
}

func TestListInvitations(t *testing.T) {
	invitations := &stubInvitations{invitations: []domain.PendingInvitation{{Id: 1, Email: "bob@example.com"}, {Id: 2, Email: "carol@example.com"}}}
	status, _, res := serveInvitations[page](t, invitations, http.MethodGet, "/projects/checkout/invitations", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if invitations.list != (domain.ListInvitationsQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", invitations.list)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["email"] != "bob@example.com" || res.Data.Items[1]["email"] != "carol@example.com" {
		t.Fatalf("data = %v", res.Data)
	}
	if _, ok := res.Data.Items[0]["email_sent"]; ok {
		t.Fatalf("data = %v, want no email_sent in the list", res.Data)
	}

	_, body, _ := serveInvitations[page](t, &stubInvitations{}, http.MethodGet, "/projects/checkout/invitations", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestListInvitationRoles(t *testing.T) {
	invitations := &stubInvitations{roles: []domain.RoleWithPolicies{
		{Id: 2, Name: domain.EditorRole, Policies: []domain.PolicyRef{{Id: 2, Name: "Editor access"}}, Version: 1},
		{Id: 3, Name: domain.ViewerRole, Policies: []domain.PolicyRef{{Id: 3, Name: "Viewer access"}}, Version: 1},
	}}
	status, _, res := serveInvitations[page](t, invitations, http.MethodGet, "/projects/checkout/invitations/roles", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if want := (domain.ListInvitationRolesQuery{Access: inviterAccess, Page: domain.PageRequest{Limit: 50}}); !reflect.DeepEqual(invitations.listRoles, want) {
		t.Fatalf("query = %+v, want %+v", invitations.listRoles, want)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["name"] != domain.EditorRole || res.Data.Items[1]["name"] != domain.ViewerRole {
		t.Fatalf("data = %v", res.Data)
	}
	if policies, ok := res.Data.Items[0]["policies"].([]any); !ok || len(policies) != 1 {
		t.Fatalf("data = %v, want each role's policies", res.Data)
	}

	_, body, _ := serveInvitations[page](t, &stubInvitations{}, http.MethodGet, "/projects/checkout/invitations/roles", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestRevokeInvitation(t *testing.T) {
	invitations := &stubInvitations{}
	status, _, res := serveInvitations[map[string]any](t, invitations, http.MethodDelete, "/projects/checkout/invitations/7", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if invitations.revoke != (domain.RevokeInvitationCommand{UserId: 1, ProjectId: 5, InvitationId: 7}) {
		t.Fatalf("command = %+v", invitations.revoke)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestAcceptInvitation(t *testing.T) {
	invitations := &stubInvitations{}
	status, _, res := serveInvitations[map[string]any](t, invitations, http.MethodPost, "/accept-invitation", `{"token": "abc"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if invitations.accept != (domain.AcceptInvitationCommand{UserId: 1, Name: "Alice", Email: "alice@example.com", Token: "abc"}) {
		t.Fatalf("command = %+v", invitations.accept)
	}
	if res.Data["id"] != float64(5) || res.Data["key"] != "checkout" || res.Data["name"] != "Checkout" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestInvitations_Error(t *testing.T) {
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
		{"create malformed json", http.MethodPost, "/projects/checkout/invitations", `{"email": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing role", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com"}`, nil, http.StatusBadRequest, "email and role_id are required", false},
		{"create missing email", http.MethodPost, "/projects/checkout/invitations", `{"role_id": 2}`, nil, http.StatusBadRequest, "email and role_id are required", false},
		{"create role id over BIGINT", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 9223372036854775808}`, nil, http.StatusBadRequest, "invalid role_id", false},
		{"create unknown role", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 99}`, fmt.Errorf("%w: unknown role 99", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: unknown role 99", true},
		{"create non-numeric role", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": "EDITOR"}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create owner as a non-owner", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 1}`, fmt.Errorf("%w: only owners can invite an owner", domain.ErrForbidden), http.StatusForbidden, "permission denied: only owners can invite an owner", true},
		{"create already a member", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 2}`, domain.ErrAlreadyMember, http.StatusConflict, domain.ErrAlreadyMember.Error(), true},
		{"create pending", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 2}`, domain.ErrInvitationPending, http.StatusConflict, domain.ErrInvitationPending.Error(), true},
		{"create too many emails", http.MethodPost, "/projects/checkout/invitations", `{"email": "bob@example.com", "role_id": 2}`, fmt.Errorf("%w: you can send 50 a day", domain.ErrTooManyInvitations), http.StatusTooManyRequests, "too many invitation emails, try again later: you can send 50 a day", true},
		{"list unexpected error", http.MethodGet, "/projects/checkout/invitations", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"roles unexpected error", http.MethodGet, "/projects/checkout/invitations/roles", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"revoke invalid id", http.MethodDelete, "/projects/checkout/invitations/abc", "", nil, http.StatusBadRequest, "invalid invitationId", false},
		{"revoke missing", http.MethodDelete, "/projects/checkout/invitations/7", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"accept missing token", http.MethodPost, "/accept-invitation", `{}`, nil, http.StatusBadRequest, "token is required", false},
		{"accept unknown token", http.MethodPost, "/accept-invitation", `{"token": "abc"}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"accept another email", http.MethodPost, "/accept-invitation", `{"token": "abc"}`, domain.ErrForbidden, http.StatusForbidden, domain.ErrForbidden.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invitations := &stubInvitations{err: tt.err}
			status, _, res := serveInvitations[any](t, invitations, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if invitations.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", invitations.called, tt.wantCalled)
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
