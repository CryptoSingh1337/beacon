package handlers

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type stubFlags struct {
	err    error
	called bool
	flags  []domain.Flag
	next   *uint64
	create domain.CreateFlagCommand
	list   domain.ListFlagsQuery
	get    domain.GetFlagQuery
	update domain.UpdateFlagCommand
	toggle domain.ToggleFlagCommand
	delete domain.DeleteFlagCommand
}

func (s *stubFlags) CreateFlag(_ context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	s.called, s.create = true, command
	return s.flag(9, command.EnvironmentId, command.Key, command.Rules)
}

func (s *stubFlags) ListFlags(_ context.Context, query domain.ListFlagsQuery) (domain.Page[domain.Flag], error) {
	s.called, s.list = true, query
	return domain.Page[domain.Flag]{Items: s.flags, NextCursor: s.next}, s.err
}

func (s *stubFlags) GetFlag(_ context.Context, query domain.GetFlagQuery) (domain.Flag, error) {
	s.called, s.get = true, query
	return s.flag(query.FlagId, query.EnvironmentId, "dark", []domain.FlagRule{{Id: "r1", Value: "true"}})
}

func (s *stubFlags) UpdateFlag(_ context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	s.called, s.update = true, command
	return s.flag(command.FlagId, command.EnvironmentId, "dark", command.Rules)
}

func (s *stubFlags) ToggleFlag(_ context.Context, command domain.ToggleFlagCommand) (domain.Flag, error) {
	s.called, s.toggle = true, command
	flag, err := s.flag(command.FlagId, command.EnvironmentId, "dark", []domain.FlagRule{{Id: "r1", Value: "true"}})
	flag.Enabled = command.Enabled
	return flag, err
}

func (s *stubFlags) DeleteFlag(_ context.Context, command domain.DeleteFlagCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func (s *stubFlags) flag(id uint64, environmentId uint64, key string, rules []domain.FlagRule) (domain.Flag, error) {
	if s.err != nil {
		return domain.Flag{}, s.err
	}
	at := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	return domain.Flag{Id: id, EnvironmentId: environmentId, Key: key, Name: "Dark mode", Type: domain.BOOLEAN, Rules: rules, StartsAt: at, Version: 1, CreatedBy: 1, CreatedAt: at}, nil
}

func serveFlags[T any](t *testing.T, flags *stubFlags, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewFlagHandler(flags)
	e := echo.New()
	e.POST("/projects/:projectKey/environments/:environmentId/flags", h.Create, signedIn, inProject, inEnvironment)
	e.GET("/projects/:projectKey/environments/:environmentId/flags", h.List, signedIn, inProject, inEnvironment)
	e.GET("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Get, signedIn, inProject, inEnvironment)
	e.PUT("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Update, signedIn, inProject, inEnvironment)
	e.PATCH("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Toggle, signedIn, inProject, inEnvironment)
	e.DELETE("/projects/:projectKey/environments/:environmentId/flags/:flagId", h.Delete, signedIn, inProject, inEnvironment)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func TestCreateFlag(t *testing.T) {
	flags := &stubFlags{}
	body := `{"key": "dark", "name": "Dark mode", "type": "JSON", "enabled": true, "ends_at": "2027-01-01T00:00:00Z",
		"rules": [{"expression": "Rider.age > 20", "value": {"theme": "dark"}}, {"value": {"theme": "light"}}]}`
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPost, "/projects/checkout/environments/4/flags", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	got := flags.create
	if got.UserId != 1 || got.EnvironmentId != 4 || got.Key != "dark" || got.Type != domain.JSON || !got.Enabled {
		t.Fatalf("command = %+v", got)
	}
	if len(got.Rules) != 2 || *got.Rules[0].Expression != "Rider.age > 20" || got.Rules[0].Value != `{"theme": "dark"}` || got.Rules[1].Expression != nil || got.Rules[1].Id != "" {
		t.Fatalf("rules = %+v, want both rules with their raw values", got.Rules)
	}
	if got.StartsAt != nil || !got.EndsAt.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("command = %+v, want no start and the given end", got)
	}
	rules, _ := res.Data["rules"].([]any)
	first, _ := rules[0].(map[string]any)
	last, _ := rules[1].(map[string]any)
	value, _ := first["value"].(map[string]any)
	if res.Data["id"] != float64(9) || res.Data["environment_id"] != float64(4) || res.Data["key"] != "dark" || value["theme"] != "dark" {
		t.Fatalf("data = %v, want the flag with its rule values as JSON", res.Data)
	}
	if expression, ok := last["expression"]; !ok || expression != nil || first["expression"] != "Rider.age > 20" {
		t.Fatalf("rules = %v, want the catch-all's expression as null", rules)
	}

	_, raw, _ := serveFlags[map[string]any](t, &stubFlags{}, http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark mode", "type": "BOOLEAN"}`)
	if !strings.Contains(raw, `"rules":[]`) {
		t.Fatalf("body = %s, want an empty rules list", raw)
	}
}

func TestListFlags(t *testing.T) {
	next := uint64(9)
	flags := &stubFlags{flags: []domain.Flag{{Id: 9, EnvironmentId: 4, Key: "dark", Type: domain.NUMBER, Rules: []domain.FlagRule{{Id: "r1", Value: "4.5"}}}}, next: &next}
	status, _, res := serveFlags[page](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.list != (domain.ListFlagsQuery{EnvironmentId: 4, Page: domain.PageRequest{Limit: 50}}) || len(res.Data.Items) != 1 || res.Data.Items[0]["key"] != "dark" {
		t.Fatalf("query = %+v, data = %v", flags.list, res.Data)
	}
	if rules, _ := res.Data.Items[0]["rules"].([]any); len(rules) != 1 || rules[0].(map[string]any)["value"] != 4.5 || rules[0].(map[string]any)["id"] != "r1" {
		t.Fatalf("items = %v, want the flag's rule", res.Data.Items)
	}
	if res.Data.NextCursor == nil || *res.Data.NextCursor != 9 {
		t.Fatalf("next_cursor = %v, want 9", res.Data.NextCursor)
	}

	_, body, _ := serveFlags[page](t, &stubFlags{}, http.MethodGet, "/projects/checkout/environments/4/flags", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestGetFlag(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodGet, "/projects/checkout/environments/4/flags/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	rules, _ := res.Data["rules"].([]any)
	if flags.get != (domain.GetFlagQuery{EnvironmentId: 4, FlagId: 9}) || res.Data["id"] != float64(9) || len(rules) != 1 || rules[0].(map[string]any)["value"] != true {
		t.Fatalf("query = %+v, data = %v", flags.get, res.Data)
	}
}

func TestUpdateFlag(t *testing.T) {
	flags := &stubFlags{}
	body := `{"version": 3, "name": "Night mode", "description": "Darker", "starts_at": "2026-11-01T00:00:00Z",
		"rules": [{"id": "r1", "expression": "Rider.age > 20", "value": false}, {"value": true}]}`
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPut, "/projects/checkout/environments/4/flags/9", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	got := flags.update
	if got.UserId != 1 || got.EnvironmentId != 4 || got.FlagId != 9 || got.Version != 3 || got.Name != "Night mode" || *got.Description != "Darker" {
		t.Fatalf("command = %+v", got)
	}
	if !got.StartsAt.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) || got.EndsAt != nil {
		t.Fatalf("command = %+v", got)
	}
	if len(got.Rules) != 2 || got.Rules[0] != (domain.FlagRule{Id: "r1", Expression: got.Rules[0].Expression, Value: "false"}) || *got.Rules[0].Expression != "Rider.age > 20" || got.Rules[1] != (domain.FlagRule{Value: "true"}) {
		t.Fatalf("rules = %+v, want the kept rule with its id and a new catch-all", got.Rules)
	}
	if rules, _ := res.Data["rules"].([]any); len(rules) != 2 || rules[0].(map[string]any)["id"] != "r1" || rules[1].(map[string]any)["value"] != true {
		t.Fatalf("data = %v", res.Data)
	}

	cleared := `{"version": 3, "name": "Night mode", "rules": [], "starts_at": "2026-11-01T00:00:00Z"}`
	if status, _, res := serveFlags[map[string]any](t, flags, http.MethodPut, "/projects/checkout/environments/4/flags/9", cleared); status != http.StatusOK || flags.update.Rules == nil || len(flags.update.Rules) != 0 {
		t.Fatalf("PUT with no rules = %d, %+v, rules %v, want 200 with an empty list", status, res.Error, flags.update.Rules)
	}
}

func TestToggleFlag(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": true}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.toggle != (domain.ToggleFlagCommand{UserId: 1, EnvironmentId: 4, FlagId: 9, Enabled: true}) {
		t.Fatalf("command = %+v", flags.toggle)
	}
	if res.Data["id"] != float64(9) || res.Data["enabled"] != true {
		t.Fatalf("data = %v, want the enabled flag", res.Data)
	}
}

func TestDeleteFlag(t *testing.T) {
	flags := &stubFlags{}
	status, _, res := serveFlags[map[string]any](t, flags, http.MethodDelete, "/projects/checkout/environments/4/flags/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if flags.delete != (domain.DeleteFlagCommand{UserId: 1, EnvironmentId: 4, FlagId: 9}) {
		t.Fatalf("command = %+v", flags.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestFlags_Error(t *testing.T) {
	update := `{"version": 1, "name": "Dark", "rules": [{"value": true}], "starts_at": "2026-11-01T00:00:00Z"}`
	create := `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rules": [{"value": true}]}`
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
		{"create missing key", http.MethodPost, "/projects/checkout/environments/4/flags", `{"name": "Dark", "type": "BOOLEAN"}`, nil, http.StatusBadRequest, "key, name and type are required", false},
		{"create rule missing value", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rules": [{"expression": "Rider.age > 20"}]}`, nil, http.StatusBadRequest, "every rule needs a value", false},
		{"create invalid body", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": 1}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create rules not a list", http.MethodPost, "/projects/checkout/environments/4/flags", `{"key": "dark", "name": "Dark", "type": "BOOLEAN", "rules": {"value": true}}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create key taken", http.MethodPost, "/projects/checkout/environments/4/flags", create, domain.ErrFlagKeyTaken, http.StatusConflict, domain.ErrFlagKeyTaken.Error(), true},
		{"create invalid rule", http.MethodPost, "/projects/checkout/environments/4/flags", create, domain.ErrInvalidRule, http.StatusBadRequest, domain.ErrInvalidRule.Error(), true},
		{"get non-numeric id", http.MethodGet, "/projects/checkout/environments/4/flags/dark", "", nil, http.StatusBadRequest, "invalid flagId", false},
		{"get missing", http.MethodGet, "/projects/checkout/environments/4/flags/9", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"update missing version", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"name": "Dark", "rules": [], "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update missing rules", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update null rules", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "rules": null, "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update missing starts_at", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "rules": []}`, nil, http.StatusBadRequest, "version, name, rules and starts_at are required", false},
		{"update rule missing value", http.MethodPut, "/projects/checkout/environments/4/flags/9", `{"version": 1, "name": "Dark", "rules": [{"id": "r1"}], "starts_at": "2026-11-01T00:00:00Z"}`, nil, http.StatusBadRequest, "every rule needs a value", false},
		{"update changed", http.MethodPut, "/projects/checkout/environments/4/flags/9", update, domain.ErrFlagChanged, http.StatusConflict, domain.ErrFlagChanged.Error(), true},
		{"update missing", http.MethodPut, "/projects/checkout/environments/4/flags/9", update, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"toggle missing enabled", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{}`, nil, http.StatusBadRequest, "enabled is required", false},
		{"toggle invalid body", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": "yes"}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"toggle missing", http.MethodPatch, "/projects/checkout/environments/4/flags/9", `{"enabled": true}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"delete missing", http.MethodDelete, "/projects/checkout/environments/4/flags/9", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := &stubFlags{err: tt.err}
			status, _, res := serveFlags[any](t, flags, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if flags.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", flags.called, tt.wantCalled)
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
