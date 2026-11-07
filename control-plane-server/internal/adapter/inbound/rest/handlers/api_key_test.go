package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubApiKeys struct {
	err     error
	called  bool
	apiKeys []domain.ScopedApiKey
	create  domain.CreateApiKeyCommand
	list    domain.ListApiKeysQuery
	revoke  domain.RevokeApiKeyCommand
}

func (s *stubApiKeys) CreateApiKey(_ context.Context, command domain.CreateApiKeyCommand) (domain.ScopedApiKey, string, error) {
	s.called, s.create = true, command
	if s.err != nil {
		return domain.ScopedApiKey{}, "", s.err
	}
	apiKey := domain.ScopedApiKey{
		Id:        7,
		ProjectId: command.ProjectId,
		Name:      command.Name,
		KeyPrefix: "bcn_9f2c",
		Scopes:    []domain.Scope{{ActionId: 4, Action: domain.EnvironmentCreate}},
		CreatedBy: "Alice",
		ExpiresAt: command.ExpiresAt,
		CreatedAt: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}
	return apiKey, "bcn_9f2cabcdefghijklmnopqrstuv", nil
}

func (s *stubApiKeys) ListApiKeys(_ context.Context, query domain.ListApiKeysQuery) (domain.Page[domain.ScopedApiKey], error) {
	s.called, s.list = true, query
	return domain.Page[domain.ScopedApiKey]{Items: s.apiKeys}, s.err
}

func (s *stubApiKeys) RevokeApiKey(_ context.Context, command domain.RevokeApiKeyCommand) error {
	s.called, s.revoke = true, command
	return s.err
}

func serveApiKeys[T any](t *testing.T, apiKeys *stubApiKeys, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewApiKeyHandler(apiKeys)
	e := echo.New()
	e.POST("/projects/:projectKey/api-keys", h.Create, signedIn, inProject, withAccess(ownerAccess))
	e.GET("/projects/:projectKey/api-keys", h.List, signedIn, inProject)
	e.DELETE("/projects/:projectKey/api-keys/:apiKeyId", h.Delete, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateApiKey(t *testing.T) {
	apiKeys := &stubApiKeys{}
	body := `{"name": "checkout-api", "action_ids": [4, 1], "expires_at": "2027-01-20T00:00:00Z"}`
	status, _, res := serveApiKeys[map[string]any](t, apiKeys, http.MethodPost, "/projects/checkout/api-keys", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	command := apiKeys.create
	if command.UserId != 1 || command.ProjectId != 5 || command.ProjectKey != "checkout" || !reflect.DeepEqual(command.Access, ownerAccess) || command.Name != "checkout-api" || !slices.Equal(command.ActionIds, []uint64{4, 1}) {
		t.Fatalf("command = %+v", command)
	}
	if command.ExpiresAt == nil || !command.ExpiresAt.Equal(time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("expires_at = %v, want 2027-01-20", command.ExpiresAt)
	}
	want := map[string]any{
		"id":           float64(7),
		"project_id":   float64(5),
		"name":         "checkout-api",
		"key_prefix":   "bcn_9f2c",
		"scopes":       []any{map[string]any{"action_id": float64(4), "action": domain.EnvironmentCreate}},
		"created_by":   "Alice",
		"last_used_at": nil,
		"expires_at":   "2027-01-20T00:00:00Z",
		"created_at":   "2026-10-20T00:00:00Z",
		"key":          "bcn_9f2cabcdefghijklmnopqrstuv",
	}
	if !reflect.DeepEqual(res.Data, want) {
		t.Fatalf("data = %v, want %v", res.Data, want)
	}
}

func TestListApiKeys(t *testing.T) {
	apiKeys := &stubApiKeys{apiKeys: []domain.ScopedApiKey{{Id: 1, Name: "ci"}, {Id: 2, Name: "checkout-api"}}}
	status, _, res := serveApiKeys[page](t, apiKeys, http.MethodGet, "/projects/checkout/api-keys", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if apiKeys.list != (domain.ListApiKeysQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", apiKeys.list)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["name"] != "ci" || res.Data.Items[1]["name"] != "checkout-api" {
		t.Fatalf("data = %v", res.Data)
	}
	if _, ok := res.Data.Items[0]["key"]; ok {
		t.Fatalf("data = %v, want no key in the list", res.Data)
	}
	if !reflect.DeepEqual(res.Data.Items[0]["scopes"], []any{}) {
		t.Fatalf("scopes = %v, want an empty array", res.Data.Items[0]["scopes"])
	}

	_, body, _ := serveApiKeys[page](t, &stubApiKeys{}, http.MethodGet, "/projects/checkout/api-keys", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestRevokeApiKey(t *testing.T) {
	apiKeys := &stubApiKeys{}
	status, _, res := serveApiKeys[map[string]any](t, apiKeys, http.MethodDelete, "/projects/checkout/api-keys/7", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if apiKeys.revoke != (domain.RevokeApiKeyCommand{UserId: 1, ProjectId: 5, ApiKeyId: 7}) {
		t.Fatalf("command = %+v", apiKeys.revoke)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestApiKeys_Error(t *testing.T) {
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
		{"create malformed json", http.MethodPost, "/projects/checkout/api-keys", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create malformed expiry", http.MethodPost, "/projects/checkout/api-keys", `{"name": "ci", "action_ids": [1], "expires_at": "tomorrow"}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing name", http.MethodPost, "/projects/checkout/api-keys", `{"action_ids": [1]}`, nil, http.StatusBadRequest, "name and action_ids are required", false},
		{"create missing actions", http.MethodPost, "/projects/checkout/api-keys", `{"name": "ci", "action_ids": []}`, nil, http.StatusBadRequest, "name and action_ids are required", false},
		{"create action id over BIGINT", http.MethodPost, "/projects/checkout/api-keys", `{"name": "ci", "action_ids": [1, 9223372036854775808]}`, nil, http.StatusBadRequest, "invalid action_ids", false},
		{"create unknown action", http.MethodPost, "/projects/checkout/api-keys", `{"name": "ci", "action_ids": [99]}`, fmt.Errorf("%w: unknown action 99", domain.ErrInvalidInput), http.StatusBadRequest, "invalid input: unknown action 99", true},
		{"create beyond the creator's permissions", http.MethodPost, "/projects/checkout/api-keys", `{"name": "ci", "action_ids": [16]}`, fmt.Errorf("%w: %s", domain.ErrForbidden, domain.FlagDelete), http.StatusForbidden, "permission denied: flag:delete", true},
		{"list unexpected error", http.MethodGet, "/projects/checkout/api-keys", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"revoke invalid id", http.MethodDelete, "/projects/checkout/api-keys/abc", "", nil, http.StatusBadRequest, "invalid apiKeyId", false},
		{"revoke missing", http.MethodDelete, "/projects/checkout/api-keys/7", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiKeys := &stubApiKeys{err: tt.err}
			status, _, res := serveApiKeys[any](t, apiKeys, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if apiKeys.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", apiKeys.called, tt.wantCalled)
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
