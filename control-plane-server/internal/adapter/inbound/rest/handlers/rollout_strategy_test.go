package handlers

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var weeklyRamp = domain.RolloutStrategy{
	Id:          7,
	ProjectId:   5,
	Name:        "Weekly ramp",
	Description: new("Ten percent, then everyone"),
	Type:        domain.GRADUAL,
	Config:      domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Steps: []domain.RolloutStep{{AfterMinutes: 0, Percentage: 10}, {AfterMinutes: 10080, Percentage: 100}}},
	Version:     2,
	CreatedAt:   time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
}

const weeklyRampConfig = `{"schema": "v1", "attribute": "Rider.id", "steps": [{"after_minutes": 0, "percentage": 10}, {"after_minutes": 10080, "percentage": 100}]}`

type stubRolloutStrategies struct {
	err        error
	called     bool
	strategies []domain.RolloutStrategy
	list       domain.ListRolloutStrategiesQuery
	create     domain.CreateRolloutStrategyCommand
	update     domain.UpdateRolloutStrategyCommand
	delete     domain.DeleteRolloutStrategyCommand
}

func (s *stubRolloutStrategies) ListRolloutStrategies(_ context.Context, query domain.ListRolloutStrategiesQuery) (domain.Page[domain.RolloutStrategy], error) {
	s.called, s.list = true, query
	return domain.Page[domain.RolloutStrategy]{Items: s.strategies}, s.err
}

func (s *stubRolloutStrategies) CreateRolloutStrategy(_ context.Context, command domain.CreateRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	s.called, s.create = true, command
	return weeklyRamp, s.err
}

func (s *stubRolloutStrategies) UpdateRolloutStrategy(_ context.Context, command domain.UpdateRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	s.called, s.update = true, command
	return weeklyRamp, s.err
}

func (s *stubRolloutStrategies) DeleteRolloutStrategy(_ context.Context, command domain.DeleteRolloutStrategyCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func serveRolloutStrategies[T any](t *testing.T, strategies *stubRolloutStrategies, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewRolloutStrategyHandler(strategies)
	e := echo.New()
	e.GET("/projects/:projectKey/rollout-strategies", h.List, signedIn, inProject)
	e.POST("/projects/:projectKey/rollout-strategies", h.Create, signedIn, inProject)
	e.PUT("/projects/:projectKey/rollout-strategies/:strategyId", h.Update, signedIn, inProject)
	e.DELETE("/projects/:projectKey/rollout-strategies/:strategyId", h.Delete, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkWeeklyRamp(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"id":          float64(7),
		"project_id":  float64(5),
		"name":        "Weekly ramp",
		"description": "Ten percent, then everyone",
		"type":        "GRADUAL",
		"config": map[string]any{"schema": "v1", "attribute": "Rider.id", "steps": []any{
			map[string]any{"after_minutes": float64(0), "percentage": float64(10)},
			map[string]any{"after_minutes": float64(10080), "percentage": float64(100)},
		}},
		"version":    float64(2),
		"created_at": "2026-10-20T00:00:00Z",
		"updated_at": nil,
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListRolloutStrategies(t *testing.T) {
	strategies := &stubRolloutStrategies{strategies: []domain.RolloutStrategy{weeklyRamp}}
	status, _, res := serveRolloutStrategies[page](t, strategies, http.MethodGet, "/projects/checkout/rollout-strategies?cursor=3&limit=10", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if strategies.list != (domain.ListRolloutStrategiesQuery{ProjectId: 5, Page: domain.PageRequest{Cursor: 3, Limit: 10}}) {
		t.Fatalf("query = %+v", strategies.list)
	}
	if len(res.Data.Items) != 1 {
		t.Fatalf("data = %v, want one strategy", res.Data)
	}
	checkWeeklyRamp(t, res.Data.Items[0])

	_, body, _ := serveRolloutStrategies[any](t, &stubRolloutStrategies{}, http.MethodGet, "/projects/checkout/rollout-strategies", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestCreateRolloutStrategy(t *testing.T) {
	strategies := &stubRolloutStrategies{}
	body := `{"name": "Weekly ramp", "description": "Ten percent, then everyone", "type": "GRADUAL", "config": ` + weeklyRampConfig + `}`
	status, _, res := serveRolloutStrategies[map[string]any](t, strategies, http.MethodPost, "/projects/checkout/rollout-strategies", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.CreateRolloutStrategyCommand{UserId: 1, ProjectId: 5, Name: "Weekly ramp", Description: new("Ten percent, then everyone"), Type: domain.GRADUAL, Config: weeklyRamp.Config}
	if !reflect.DeepEqual(strategies.create, want) {
		t.Fatalf("command = %+v, want %+v", strategies.create, want)
	}
	checkWeeklyRamp(t, res.Data)
}

func TestUpdateRolloutStrategy(t *testing.T) {
	strategies := &stubRolloutStrategies{}
	body := `{"version": 1, "name": "Five percent", "type": "PERCENTAGE", "config": {"schema": "v1", "attribute": "Rider.id", "percentage": 5}}`
	status, _, res := serveRolloutStrategies[map[string]any](t, strategies, http.MethodPut, "/projects/checkout/rollout-strategies/7", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.UpdateRolloutStrategyCommand{UserId: 1, ProjectId: 5, StrategyId: 7, Version: 1, Name: "Five percent", Type: domain.PERCENTAGE,
		Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: new(5.0)}}
	if !reflect.DeepEqual(strategies.update, want) {
		t.Fatalf("command = %+v, want %+v", strategies.update, want)
	}
	checkWeeklyRamp(t, res.Data)
}

func TestDeleteRolloutStrategy(t *testing.T) {
	strategies := &stubRolloutStrategies{}
	status, _, res := serveRolloutStrategies[any](t, strategies, http.MethodDelete, "/projects/checkout/rollout-strategies/7", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if strategies.delete != (domain.DeleteRolloutStrategyCommand{UserId: 1, ProjectId: 5, StrategyId: 7}) {
		t.Fatalf("command = %+v", strategies.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestRolloutStrategies_Error(t *testing.T) {
	create := `{"name": "Weekly ramp", "type": "GRADUAL", "config": ` + weeklyRampConfig + `}`
	update := `{"version": 1, "name": "Weekly ramp", "type": "GRADUAL", "config": ` + weeklyRampConfig + `}`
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
		{"list invalid limit", http.MethodGet, "/projects/checkout/rollout-strategies?limit=0", "", nil, http.StatusBadRequest, "invalid input: limit must be between 1 and 100", false},
		{"create missing config", http.MethodPost, "/projects/checkout/rollout-strategies", `{"name": "x", "type": "PERCENTAGE"}`, nil, http.StatusBadRequest, "name, type and config are required", false},
		{"create missing type", http.MethodPost, "/projects/checkout/rollout-strategies", `{"name": "x", "config": {}}`, nil, http.StatusBadRequest, "name, type and config are required", false},
		{"create invalid body", http.MethodPost, "/projects/checkout/rollout-strategies", `{"name": 1}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create unknown config key", http.MethodPost, "/projects/checkout/rollout-strategies", `{"name": "x", "type": "PERCENTAGE", "config": {"schema": "v1", "attribute": "Rider.id", "percentage": 5, "salt": "y"}}`, nil, http.StatusBadRequest, `invalid config: json: unknown field "salt"`, false},
		{"create invalid config", http.MethodPost, "/projects/checkout/rollout-strategies", create, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"create name taken", http.MethodPost, "/projects/checkout/rollout-strategies", create, domain.ErrRolloutStrategyNameTaken, http.StatusConflict, domain.ErrRolloutStrategyNameTaken.Error(), true},
		{"update missing version", http.MethodPut, "/projects/checkout/rollout-strategies/7", create, nil, http.StatusBadRequest, "version, name, type and config are required", false},
		{"update non-numeric id", http.MethodPut, "/projects/checkout/rollout-strategies/weekly", update, nil, http.StatusBadRequest, "invalid strategyId", false},
		{"update changed", http.MethodPut, "/projects/checkout/rollout-strategies/7", update, domain.ErrRolloutStrategyChanged, http.StatusConflict, domain.ErrRolloutStrategyChanged.Error(), true},
		{"update missing", http.MethodPut, "/projects/checkout/rollout-strategies/7", update, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"delete missing", http.MethodDelete, "/projects/checkout/rollout-strategies/7", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategies := &stubRolloutStrategies{err: tt.err}
			status, _, res := serveRolloutStrategies[any](t, strategies, tt.method, tt.path, tt.body)
			if status != tt.status || res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("status = %d, error = %+v, want %d %q", status, res.Error, tt.status, tt.message)
			}
			if strategies.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", strategies.called, tt.wantCalled)
			}
		})
	}
}
