package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubAccount struct {
	err           error
	called        bool
	organizations []domain.OrganizationWithCounts
	preview       domain.GetAccountDeletionQuery
	deletion      domain.DeleteAccountCommand
}

func (s *stubAccount) GetAccountDeletion(_ context.Context, query domain.GetAccountDeletionQuery) ([]domain.OrganizationWithCounts, error) {
	s.called, s.preview = true, query
	return s.organizations, s.err
}

func (s *stubAccount) DeleteAccount(_ context.Context, command domain.DeleteAccountCommand) error {
	s.called, s.deletion = true, command
	return s.err
}

func callAccount[T any](t *testing.T, account *stubAccount, method string, body string) (int, result[T]) {
	t.Helper()
	h := NewAccountHandler(account)
	e := echo.New()
	e.GET("/me/deletion", h.GetDeletion, signedIn)
	e.DELETE("/me", h.Delete, signedIn)

	path := "/me"
	if method == http.MethodGet {
		path = "/me/deletion"
	}
	status, _, res := serve[T](t, e, jsonRequest(method, path, body))
	return status, res
}

func TestAccount_GetDeletion(t *testing.T) {
	account := &stubAccount{organizations: []domain.OrganizationWithCounts{
		{Id: 4, Key: "acme", Name: "Acme", MemberCount: 3, ProjectCount: 2},
	}}
	status, res := callAccount[map[string][]map[string]any](t, account, http.MethodGet, "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if account.preview != (domain.GetAccountDeletionQuery{UserId: 1}) {
		t.Fatalf("query = %+v", account.preview)
	}
	want := []map[string]any{{"id": float64(4), "key": "acme", "name": "Acme", "member_count": float64(3), "project_count": float64(2)}}
	if !reflect.DeepEqual(res.Data["organizations"], want) {
		t.Fatalf("organizations = %v, want %v", res.Data["organizations"], want)
	}
}

func TestAccount_GetDeletion_None(t *testing.T) {
	status, body := callAccount[map[string][]map[string]any](t, &stubAccount{}, http.MethodGet, "")
	if status != http.StatusOK || body.Data["organizations"] == nil || len(body.Data["organizations"]) != 0 {
		t.Fatalf("status = %d, data = %v, want 200 with an empty list", status, body.Data)
	}
}

func TestAccount_Delete(t *testing.T) {
	tests := []struct {
		name string
		body string
		want domain.DeleteAccountCommand
	}{
		{"with a code", `{"code": "123456"}`, domain.DeleteAccountCommand{UserId: 1, Code: "123456"}},
		{"without a body", "", domain.DeleteAccountCommand{UserId: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &stubAccount{}
			status, res := callAccount[map[string]any](t, account, http.MethodDelete, tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if account.deletion != tt.want {
				t.Fatalf("command = %+v, want %+v", account.deletion, tt.want)
			}
			if res.Data != nil || res.Error != nil {
				t.Fatalf("response = %+v, want no data and no error", res)
			}
		})
	}
}

func TestAccount_Error(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"malformed json", http.MethodDelete, `{"code": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"code required", http.MethodDelete, `{}`, fmt.Errorf("%w: code is required", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: code is required", true},
		{"wrong code", http.MethodDelete, `{"code": "000000"}`, fmt.Errorf("%w: code is incorrect", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: code is incorrect", true},
		{"too many codes", http.MethodDelete, `{"code": "000000"}`, domain.ErrTooManyCodeAttempts, http.StatusTooManyRequests, domain.ErrTooManyCodeAttempts.Error(), true},
		{"database busy", http.MethodDelete, `{"code": "000000"}`, domain.ErrDatabaseBusy, http.StatusServiceUnavailable, domain.ErrDatabaseBusy.Error(), true},
		{"preview unexpected error", http.MethodGet, "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &stubAccount{err: tt.err}
			status, res := callAccount[any](t, account, tt.method, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if account.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", account.called, tt.wantCalled)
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
