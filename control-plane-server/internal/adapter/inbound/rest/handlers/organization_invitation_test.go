package handlers

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubOrganizationInvitations struct {
	err         error
	emailFailed bool
	called      bool
	invitations []domain.PendingOrganizationInvitation
	invite      domain.InviteOrganizationMemberCommand
	list        domain.ListOrganizationInvitationsQuery
	revoke      domain.RevokeOrganizationInvitationCommand
	accept      domain.AcceptOrganizationInvitationCommand
}

func (s *stubOrganizationInvitations) InviteOrganizationMember(_ context.Context, command domain.InviteOrganizationMemberCommand) (domain.PendingOrganizationInvitation, bool, error) {
	s.called, s.invite = true, command
	if s.err != nil {
		return domain.PendingOrganizationInvitation{}, false, s.err
	}
	invitation := domain.PendingOrganizationInvitation{
		Id:             7,
		OrganizationId: command.OrganizationId,
		Email:          command.Email,
		Role:           command.Role,
		InvitedBy:      "Alice",
		ExpiresAt:      time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC),
		CreatedAt:      time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}
	return invitation, !s.emailFailed, nil
}

func (s *stubOrganizationInvitations) ListOrganizationInvitations(_ context.Context, query domain.ListOrganizationInvitationsQuery) (domain.Page[domain.PendingOrganizationInvitation], error) {
	s.called, s.list = true, query
	return domain.Page[domain.PendingOrganizationInvitation]{Items: s.invitations}, s.err
}

func (s *stubOrganizationInvitations) RevokeOrganizationInvitation(_ context.Context, command domain.RevokeOrganizationInvitationCommand) error {
	s.called, s.revoke = true, command
	return s.err
}

func (s *stubOrganizationInvitations) AcceptOrganizationInvitation(_ context.Context, command domain.AcceptOrganizationInvitationCommand) (domain.Organization, error) {
	s.called, s.accept = true, command
	if s.err != nil {
		return domain.Organization{}, s.err
	}
	return domain.Organization{Id: 4, Key: "acme", Name: "Acme"}, nil
}

func serveOrganizationInvitations[T any](t *testing.T, invitations *stubOrganizationInvitations, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewOrganizationInvitationHandler(invitations)
	e := echo.New()
	e.POST("/organizations/:orgKey/invitations", h.Create, signedIn, inOrganization)
	e.GET("/organizations/:orgKey/invitations", h.List, signedIn, inOrganization)
	e.DELETE("/organizations/:orgKey/invitations/:invitationId", h.Delete, signedIn, inOrganization)
	e.POST("/accept-organization-invitation", h.Accept, signedIn)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateOrganizationInvitation(t *testing.T) {
	for _, emailFailed := range []bool{false, true} {
		invitations := &stubOrganizationInvitations{emailFailed: emailFailed}
		status, _, res := serveOrganizationInvitations[map[string]any](t, invitations, http.MethodPost, "/organizations/acme/invitations", `{"email": "bob@example.com", "role": "ADMIN"}`)
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
		}
		want := domain.InviteOrganizationMemberCommand{UserId: 1, OrganizationId: 4, Email: "bob@example.com", Role: domain.ADMIN}
		if invitations.invite != want {
			t.Fatalf("command = %+v, want %+v", invitations.invite, want)
		}
		if res.Data["id"] != float64(7) || res.Data["organization_id"] != float64(4) || res.Data["role"] != "ADMIN" || res.Data["invited_by"] != "Alice" {
			t.Fatalf("data = %v", res.Data)
		}
		if res.Data["email_sent"] != !emailFailed {
			t.Fatalf("email_sent = %v, want %v", res.Data["email_sent"], !emailFailed)
		}
	}
}

func TestListOrganizationInvitations(t *testing.T) {
	invitations := &stubOrganizationInvitations{invitations: []domain.PendingOrganizationInvitation{{Id: 1, Email: "bob@example.com", Role: domain.MEMBER}}}
	status, _, res := serveOrganizationInvitations[page](t, invitations, http.MethodGet, "/organizations/acme/invitations", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if invitations.list != (domain.ListOrganizationInvitationsQuery{OrganizationId: 4, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", invitations.list)
	}
	if len(res.Data.Items) != 1 || res.Data.Items[0]["email"] != "bob@example.com" || res.Data.Items[0]["role"] != "MEMBER" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestRevokeOrganizationInvitation(t *testing.T) {
	invitations := &stubOrganizationInvitations{}
	status, _, res := serveOrganizationInvitations[any](t, invitations, http.MethodDelete, "/organizations/acme/invitations/7", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if invitations.revoke != (domain.RevokeOrganizationInvitationCommand{UserId: 1, OrganizationId: 4, InvitationId: 7}) {
		t.Fatalf("command = %+v", invitations.revoke)
	}
}

func TestAcceptOrganizationInvitation(t *testing.T) {
	invitations := &stubOrganizationInvitations{}
	status, _, res := serveOrganizationInvitations[map[string]any](t, invitations, http.MethodPost, "/accept-organization-invitation", `{"token": "secret"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.AcceptOrganizationInvitationCommand{UserId: 1, Name: "Alice", Email: "alice@example.com", Token: "secret"}
	if invitations.accept != want {
		t.Fatalf("command = %+v, want %+v", invitations.accept, want)
	}
	if res.Data["key"] != "acme" || res.Data["name"] != "Acme" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestOrganizationInvitations_Error(t *testing.T) {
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
		{"create missing role", http.MethodPost, "/organizations/acme/invitations", `{"email": "bob@example.com"}`, nil, http.StatusBadRequest, "email and role are required", false},
		{"create already a member", http.MethodPost, "/organizations/acme/invitations", `{"email": "bob@example.com", "role": "MEMBER"}`, domain.ErrAlreadyOrganizationMember, http.StatusConflict, domain.ErrAlreadyOrganizationMember.Error(), true},
		{"create too many emails", http.MethodPost, "/organizations/acme/invitations", `{"email": "bob@example.com", "role": "MEMBER"}`, domain.ErrTooManyInvitations, http.StatusTooManyRequests, domain.ErrTooManyInvitations.Error(), true},
		{"revoke non-numeric id", http.MethodDelete, "/organizations/acme/invitations/x", "", nil, http.StatusBadRequest, "invalid invitationId", false},
		{"accept missing token", http.MethodPost, "/accept-organization-invitation", `{}`, nil, http.StatusBadRequest, "token is required", false},
		{"accept as a member", http.MethodPost, "/accept-organization-invitation", `{"token": "secret"}`, domain.ErrAlreadyOrganizationMember, http.StatusConflict, domain.ErrAlreadyOrganizationMember.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invitations := &stubOrganizationInvitations{err: tt.err}
			status, _, res := serveOrganizationInvitations[any](t, invitations, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if invitations.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", invitations.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
		})
	}
}
