package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubUserApiKeys struct {
	err     error
	called  bool
	apiKeys []domain.UserApiKey
	create  domain.CreateUserApiKeyCommand
	list    domain.ListUserApiKeysQuery
	revoke  domain.RevokeUserApiKeyCommand
}

func (s *stubUserApiKeys) CreateUserApiKey(_ context.Context, command domain.CreateUserApiKeyCommand) (domain.UserApiKey, string, error) {
	s.called, s.create = true, command
	return domain.UserApiKey{Id: 7, UserId: command.UserId, Name: command.Name, KeyHash: "secret-hash", KeyPrefix: "bcn_u_abcd", ExpiresAt: command.ExpiresAt, CreatedAt: time.Date(2026, 10, 24, 0, 0, 0, 0, time.UTC)}, "bcn_u_abcdefghijklmnopqrstuvwxyz", s.err
}

func (s *stubUserApiKeys) ListUserApiKeys(_ context.Context, query domain.ListUserApiKeysQuery) ([]domain.UserApiKey, error) {
	s.called, s.list = true, query
	return s.apiKeys, s.err
}

func (s *stubUserApiKeys) RevokeUserApiKey(_ context.Context, command domain.RevokeUserApiKeyCommand) error {
	s.called, s.revoke = true, command
	return s.err
}

func serveUserApiKeys[T any](t *testing.T, apiKeys *stubUserApiKeys, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewUserApiKeyHandler(apiKeys)
	e := echo.New()
	e.POST("/me/api-keys", h.Create, signedIn)
	e.GET("/me/api-keys", h.List, signedIn)
	e.DELETE("/me/api-keys/:apiKeyId", h.Delete, signedIn)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateUserApiKey(t *testing.T) {
	apiKeys := &stubUserApiKeys{}
	status, body, res := serveUserApiKeys[map[string]any](t, apiKeys, http.MethodPost, "/me/api-keys", `{"name":"ci","expires_at":"2027-01-20T00:00:00Z","user_id":99,"permission_ids":[1]}`)
	if status != http.StatusCreated || res.Data["key"] != "bcn_u_abcdefghijklmnopqrstuvwxyz" || res.Data["name"] != "ci" || res.Data["key_prefix"] != "bcn_u_abcd" || res.Data["last_used_at"] != nil {
		t.Fatalf("Create = %d, %s", status, body)
	}
	if apiKeys.create.UserId != 1 || apiKeys.create.Name != "ci" || apiKeys.create.ExpiresAt == nil || !apiKeys.create.ExpiresAt.Equal(time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("command = %+v", apiKeys.create)
	}
	for _, field := range []string{"key_hash", "user_id", "scopes", "secret-hash"} {
		if strings.Contains(body, field) {
			t.Fatalf("response exposed %s: %s", field, body)
		}
	}
}

func TestCreateUserApiKey_NoStore(t *testing.T) {
	e := echo.New()
	e.POST("/me/api-keys", NewUserApiKeyHandler(&stubUserApiKeys{}).Create, signedIn)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, jsonRequest(http.MethodPost, "/me/api-keys", `{"name":"ci"}`))
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("create status = %d, cache control = %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
}

func TestListUserApiKeys(t *testing.T) {
	apiKeys := &stubUserApiKeys{apiKeys: []domain.UserApiKey{{Id: 7, Name: "ci", KeyHash: "secret-hash"}}}
	status, body, res := serveUserApiKeys[[]map[string]any](t, apiKeys, http.MethodGet, "/me/api-keys?user_id=99", "")
	if status != http.StatusOK || len(res.Data) != 1 || res.Data[0]["name"] != "ci" || apiKeys.list.UserId != 1 {
		t.Fatalf("List = %d, %s; query = %+v", status, body, apiKeys.list)
	}
	if _, exists := res.Data[0]["key"]; exists || strings.Contains(body, "secret-hash") || strings.Contains(body, "key_hash") {
		t.Fatalf("list leaked secret: %s", body)
	}
	_, body, _ = serveUserApiKeys[any](t, &stubUserApiKeys{}, http.MethodGet, "/me/api-keys", "")
	if !strings.Contains(body, `"data":[]`) {
		t.Fatalf("empty list = %s", body)
	}
}

func TestRevokeUserApiKey(t *testing.T) {
	apiKeys := &stubUserApiKeys{}
	status, body, res := serveUserApiKeys[any](t, apiKeys, http.MethodDelete, "/me/api-keys/7?user_id=99", `{"user_id":99}`)
	if status != http.StatusOK || res.Data != nil || apiKeys.revoke != (domain.RevokeUserApiKeyCommand{UserId: 1, ApiKeyId: 7}) {
		t.Fatalf("Revoke = %d, %s; command = %+v", status, body, apiKeys.revoke)
	}
}

func TestUserApiKeys_Errors(t *testing.T) {
	for _, tt := range []struct {
		name   string
		method string
		path   string
		body   string
		err    error
		status int
		called bool
	}{
		{"malformed JSON", http.MethodPost, "/me/api-keys", `{"name":`, nil, http.StatusBadRequest, false},
		{"malformed expiry", http.MethodPost, "/me/api-keys", `{"name":"ci","expires_at":"tomorrow"}`, nil, http.StatusBadRequest, false},
		{"missing name", http.MethodPost, "/me/api-keys", `{}`, nil, http.StatusBadRequest, false},
		{"invalid name", http.MethodPost, "/me/api-keys", `{"name":"  "}`, domain.ErrInvalidInput, http.StatusBadRequest, true},
		{"invalid expiry", http.MethodPost, "/me/api-keys", `{"name":"ci","expires_at":"2020-01-01T00:00:00Z"}`, domain.ErrInvalidInput, http.StatusBadRequest, true},
		{"create storage error", http.MethodPost, "/me/api-keys", `{"name":"ci"}`, errors.New("secret database details"), http.StatusInternalServerError, true},
		{"list storage error", http.MethodGet, "/me/api-keys", "", errors.New("secret database details"), http.StatusInternalServerError, true},
		{"invalid id", http.MethodDelete, "/me/api-keys/abc", "", nil, http.StatusBadRequest, false},
		{"another user's or revoked key", http.MethodDelete, "/me/api-keys/7", "", domain.ErrNotFound, http.StatusNotFound, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			apiKeys := &stubUserApiKeys{err: tt.err}
			status, body, res := serveUserApiKeys[any](t, apiKeys, tt.method, tt.path, tt.body)
			if status != tt.status || apiKeys.called != tt.called || res.Error == nil || res.Data != nil || strings.Contains(body, "secret") {
				t.Fatalf("response = %d, %s; called = %v", status, body, apiKeys.called)
			}
		})
	}
}
