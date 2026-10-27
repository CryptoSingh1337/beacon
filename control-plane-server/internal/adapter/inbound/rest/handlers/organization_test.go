package handlers

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubOrganizations struct {
	err           error
	called        bool
	organizations []domain.OrganizationWithRole
	create        domain.CreateOrganizationCommand
	list          domain.ListOrganizationsQuery
	update        domain.UpdateOrganizationCommand
	delete        domain.DeleteOrganizationCommand
}

func (s *stubOrganizations) CreateOrganization(_ context.Context, command domain.CreateOrganizationCommand) (domain.Organization, error) {
	s.called, s.create = true, command
	return s.organization(4, command.Name)
}

func (s *stubOrganizations) ListOrganizations(_ context.Context, query domain.ListOrganizationsQuery) (domain.Page[domain.OrganizationWithRole], error) {
	s.called, s.list = true, query
	return domain.Page[domain.OrganizationWithRole]{Items: s.organizations}, s.err
}

func (s *stubOrganizations) GetOrganization(_ context.Context, _ domain.GetOrganizationQuery) (domain.Organization, error) {
	s.called = true
	return domain.Organization{}, s.err
}

func (s *stubOrganizations) UpdateOrganization(_ context.Context, command domain.UpdateOrganizationCommand) (domain.Organization, error) {
	s.called, s.update = true, command
	return s.organization(command.OrganizationId, command.Name)
}

func (s *stubOrganizations) DeleteOrganization(_ context.Context, command domain.DeleteOrganizationCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func (s *stubOrganizations) organization(id uint64, name string) (domain.Organization, error) {
	if s.err != nil {
		return domain.Organization{}, s.err
	}
	return domain.Organization{Id: id, Key: "acme", Name: name, CreatedBy: 1, CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)}, nil
}

func serveOrganizations[T any](t *testing.T, organizations *stubOrganizations, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewOrganizationHandler(organizations)
	e := echo.New()
	e.POST("/organizations", h.Create, signedIn)
	e.GET("/organizations", h.List, signedIn)
	e.GET("/organizations/:orgKey", h.Get, signedIn, inOrganization)
	e.PUT("/organizations/:orgKey", h.Update, signedIn, inOrganization)
	e.DELETE("/organizations/:orgKey", h.Delete, signedIn, inOrganization)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateOrganization(t *testing.T) {
	organizations := &stubOrganizations{}
	status, _, res := serveOrganizations[map[string]any](t, organizations, http.MethodPost, "/organizations", `{"name": "Acme"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	if organizations.create != (domain.CreateOrganizationCommand{UserId: 1, Name: "Acme"}) {
		t.Fatalf("command = %+v", organizations.create)
	}
	if res.Data["id"] != float64(4) || res.Data["key"] != "acme" || res.Data["name"] != "Acme" {
		t.Fatalf("data = %v", res.Data)
	}
	if _, ok := res.Data["role"]; ok {
		t.Fatalf("data = %v, want no role", res.Data)
	}
}

func TestListOrganizations(t *testing.T) {
	organizations := &stubOrganizations{organizations: []domain.OrganizationWithRole{
		{Id: 4, Key: "acme", Name: "Acme", Role: domain.OWNER},
		{Id: 6, Key: "globex", Name: "Globex", Role: domain.MEMBER},
	}}
	status, _, res := serveOrganizations[page](t, organizations, http.MethodGet, "/organizations", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if organizations.list != (domain.ListOrganizationsQuery{UserId: 1, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", organizations.list)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["key"] != "acme" || res.Data.Items[0]["role"] != "OWNER" || res.Data.Items[1]["role"] != "MEMBER" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestGetOrganization(t *testing.T) {
	organizations := &stubOrganizations{}
	status, _, res := serveOrganizations[map[string]any](t, organizations, http.MethodGet, "/organizations/acme", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if organizations.called || res.Data["id"] != float64(4) || res.Data["name"] != "Acme" {
		t.Fatalf("service called = %v, data = %v, want the organization the guard loaded", organizations.called, res.Data)
	}
}

func TestUpdateOrganization(t *testing.T) {
	organizations := &stubOrganizations{}
	status, _, res := serveOrganizations[map[string]any](t, organizations, http.MethodPut, "/organizations/acme", `{"name": "Acme Inc"}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if organizations.update != (domain.UpdateOrganizationCommand{UserId: 1, OrganizationId: 4, Name: "Acme Inc"}) {
		t.Fatalf("command = %+v", organizations.update)
	}
	if res.Data["name"] != "Acme Inc" {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestDeleteOrganization(t *testing.T) {
	organizations := &stubOrganizations{}
	status, _, res := serveOrganizations[map[string]any](t, organizations, http.MethodDelete, "/organizations/acme", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if organizations.delete != (domain.DeleteOrganizationCommand{UserId: 1, OrganizationId: 4}) {
		t.Fatalf("command = %+v", organizations.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestOrganizations_Error(t *testing.T) {
	forbidden := fmt.Errorf("%w: %s", domain.ErrForbidden, domain.OrganizationDelete)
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
		{"create malformed json", http.MethodPost, "/organizations", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing name", http.MethodPost, "/organizations", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"update missing name", http.MethodPut, "/organizations/acme", `{}`, nil, http.StatusBadRequest, "name is required", false},
		{"update invalid name", http.MethodPut, "/organizations/acme", `{"name": " "}`, fmt.Errorf("%w: name is required", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: name is required", true},
		{"delete forbidden", http.MethodDelete, "/organizations/acme", "", forbidden, http.StatusForbidden, forbidden.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			organizations := &stubOrganizations{err: tt.err}
			status, _, res := serveOrganizations[any](t, organizations, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if organizations.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", organizations.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
		})
	}
}
