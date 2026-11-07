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

var riderCity = domain.ContextAttribute{
	Id:            9,
	ProjectId:     5,
	Path:          "Rider.city",
	Type:          domain.AttributeString,
	Description:   new("Where the ride starts"),
	AllowedValues: []string{"BLR", "DEL"},
	Identifier:    true,
	Version:       2,
	CreatedAt:     time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
}

type stubContextAttributes struct {
	err          error
	called       bool
	attributes   []domain.ContextAttribute
	imported     domain.ContextAttributeImport
	flags        []domain.FlagRef
	segments     []domain.Segment
	checks       []domain.RuleCheck
	list         domain.ListContextAttributesQuery
	create       domain.CreateContextAttributeCommand
	importCmd    domain.ImportContextAttributesCommand
	update       domain.UpdateContextAttributeCommand
	delete       domain.DeleteContextAttributeCommand
	listFlags    domain.ListContextAttributeFlagsQuery
	listSegments domain.ListContextAttributeSegmentsQuery
	check        domain.CheckRulesQuery
}

func (s *stubContextAttributes) ListContextAttributes(_ context.Context, query domain.ListContextAttributesQuery) (domain.Page[domain.ContextAttribute], error) {
	s.called, s.list = true, query
	return domain.Page[domain.ContextAttribute]{Items: s.attributes}, s.err
}

func (s *stubContextAttributes) CreateContextAttribute(_ context.Context, command domain.CreateContextAttributeCommand) (domain.ContextAttribute, error) {
	s.called, s.create = true, command
	return riderCity, s.err
}

func (s *stubContextAttributes) ImportContextAttributes(_ context.Context, command domain.ImportContextAttributesCommand) (domain.ContextAttributeImport, error) {
	s.called, s.importCmd = true, command
	return s.imported, s.err
}

func (s *stubContextAttributes) UpdateContextAttribute(_ context.Context, command domain.UpdateContextAttributeCommand) (domain.ContextAttribute, error) {
	s.called, s.update = true, command
	return riderCity, s.err
}

func (s *stubContextAttributes) DeleteContextAttribute(_ context.Context, command domain.DeleteContextAttributeCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func (s *stubContextAttributes) ListContextAttributeFlags(_ context.Context, query domain.ListContextAttributeFlagsQuery) (domain.Page[domain.FlagRef], error) {
	s.called, s.listFlags = true, query
	return domain.Page[domain.FlagRef]{Items: s.flags}, s.err
}

func (s *stubContextAttributes) ListContextAttributeSegments(_ context.Context, query domain.ListContextAttributeSegmentsQuery) (domain.Page[domain.Segment], error) {
	s.called, s.listSegments = true, query
	return domain.Page[domain.Segment]{Items: s.segments}, s.err
}

func (s *stubContextAttributes) CheckRules(_ context.Context, query domain.CheckRulesQuery) ([]domain.RuleCheck, error) {
	s.called, s.check = true, query
	return s.checks, s.err
}

var checkoutAccess = domain.Access{ProjectId: 5, ProjectKey: "checkout", Roles: []string{domain.ViewerRole}}

func serveContextAttributes[T any](t *testing.T, attributes *stubContextAttributes, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewContextAttributeHandler(attributes)
	e := echo.New()
	e.GET("/projects/:projectKey/attributes", h.List, signedIn, inProject)
	e.POST("/projects/:projectKey/attributes", h.Create, signedIn, inProject)
	e.POST("/projects/:projectKey/attributes/import", h.Import, signedIn, inProject)
	e.POST("/projects/:projectKey/attributes/check", h.Check, signedIn, inProject)
	e.PUT("/projects/:projectKey/attributes/:attributeId", h.Update, signedIn, inProject)
	e.DELETE("/projects/:projectKey/attributes/:attributeId", h.Delete, signedIn, inProject)
	e.GET("/projects/:projectKey/attributes/:attributeId/flags", h.ListFlags, signedIn, inProject, withAccess(checkoutAccess))
	e.GET("/projects/:projectKey/attributes/:attributeId/segments", h.ListSegments, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkRiderCity(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"id":             float64(9),
		"project_id":     float64(5),
		"path":           "Rider.city",
		"type":           "STRING",
		"description":    "Where the ride starts",
		"allowed_values": []any{"BLR", "DEL"},
		"identifier":     true,
		"version":        float64(2),
		"created_at":     "2026-10-20T00:00:00Z",
		"updated_at":     nil,
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListContextAttributes(t *testing.T) {
	age := domain.ContextAttribute{Id: 3, ProjectId: 5, Path: "Rider.age", Type: domain.AttributeNumber, Version: 1}
	attributes := &stubContextAttributes{attributes: []domain.ContextAttribute{age, riderCity}}
	status, _, res := serveContextAttributes[page](t, attributes, http.MethodGet, "/projects/checkout/attributes", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if attributes.list != (domain.ListContextAttributesQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", attributes.list)
	}
	if len(res.Data.Items) != 2 || res.Data.Items[0]["allowed_values"] != nil || res.Data.Items[0]["description"] != nil {
		t.Fatalf("data = %v, want Rider.age without allowed values or description first", res.Data)
	}
	checkRiderCity(t, res.Data.Items[1])
}

func TestCreateContextAttribute(t *testing.T) {
	attributes := &stubContextAttributes{}
	body := `{"path": "Rider.city", "type": "STRING", "description": "Where the ride starts", "allowed_values": ["BLR", "DEL"], "identifier": true}`
	status, _, res := serveContextAttributes[map[string]any](t, attributes, http.MethodPost, "/projects/checkout/attributes", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.CreateContextAttributeCommand{
		UserId:        1,
		ProjectId:     5,
		Path:          "Rider.city",
		Type:          domain.AttributeString,
		Description:   new("Where the ride starts"),
		AllowedValues: []string{"BLR", "DEL"},
		Identifier:    true,
	}
	if !reflect.DeepEqual(attributes.create, want) {
		t.Fatalf("command = %+v, want %+v", attributes.create, want)
	}
	checkRiderCity(t, res.Data)
}

func TestImportContextAttributes(t *testing.T) {
	attributes := &stubContextAttributes{imported: domain.ContextAttributeImport{
		Added:   []domain.ContextAttribute{riderCity},
		Skipped: []domain.SkippedAttribute{{Path: "Rider.phone", Reason: "null has no type"}},
	}}
	body := `{"sample": {"Rider": {"city": "BLR", "phone": null}}}`
	status, _, res := serveContextAttributes[map[string]any](t, attributes, http.MethodPost, "/projects/checkout/attributes/import", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.ImportContextAttributesCommand{UserId: 1, ProjectId: 5, Sample: map[string]any{"Rider": map[string]any{"city": "BLR", "phone": nil}}}
	if !reflect.DeepEqual(attributes.importCmd, want) {
		t.Fatalf("command = %+v, want %+v", attributes.importCmd, want)
	}
	added, _ := res.Data["added"].([]any)
	if len(added) != 1 {
		t.Fatalf("data = %v, want one added attribute", res.Data)
	}
	checkRiderCity(t, added[0].(map[string]any))
	wantSkipped := []any{map[string]any{"path": "Rider.phone", "reason": "null has no type"}}
	if !reflect.DeepEqual(res.Data["skipped"], wantSkipped) {
		t.Fatalf("skipped = %v, want %v", res.Data["skipped"], wantSkipped)
	}

	_, body, _ = serveContextAttributes[any](t, &stubContextAttributes{}, http.MethodPost, "/projects/checkout/attributes/import", `{"sample": {}}`)
	if !strings.Contains(body, `"data":{"added":[],"skipped":[]}`) {
		t.Fatalf("body = %s, want empty lists", body)
	}
}

func TestCheckRules(t *testing.T) {
	invalid := fmt.Errorf("%w: line 1:11 missing NUMBER at '<EOF>'", domain.ErrInvalidRule)
	attributes := &stubContextAttributes{checks: []domain.RuleCheck{
		{Warnings: []domain.RuleWarning{{Code: domain.RuleWarningUnknownAttribute, Path: "Rider.plan", Message: "Rider.plan isn't a declared attribute"}}},
		{Err: invalid, Warnings: []domain.RuleWarning{}},
	}}
	body := `{"expressions": ["Rider.plan == \"pro\"", "Rider.age >"]}`
	status, _, res := serveContextAttributes[map[string]any](t, attributes, http.MethodPost, "/projects/checkout/attributes/check", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	wantQuery := domain.CheckRulesQuery{ProjectId: 5, Expressions: []string{`Rider.plan == "pro"`, "Rider.age >"}}
	if !reflect.DeepEqual(attributes.check, wantQuery) {
		t.Fatalf("query = %+v, want %+v", attributes.check, wantQuery)
	}
	want := map[string]any{"results": []any{
		map[string]any{"error": nil, "warnings": []any{map[string]any{"code": "UNKNOWN_ATTRIBUTE", "path": "Rider.plan", "message": "Rider.plan isn't a declared attribute"}}},
		map[string]any{"error": invalid.Error(), "warnings": []any{}},
	}}
	if !reflect.DeepEqual(res.Data, want) {
		t.Fatalf("data = %v, want %v", res.Data, want)
	}
}

func TestUpdateContextAttribute(t *testing.T) {
	attributes := &stubContextAttributes{}
	body := `{"version": 1, "type": "STRING", "description": "Where the ride starts", "allowed_values": ["BLR", "DEL"], "identifier": true}`
	status, _, res := serveContextAttributes[map[string]any](t, attributes, http.MethodPut, "/projects/checkout/attributes/9", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.UpdateContextAttributeCommand{
		UserId:        1,
		ProjectId:     5,
		AttributeId:   9,
		Version:       1,
		Type:          domain.AttributeString,
		Description:   new("Where the ride starts"),
		AllowedValues: []string{"BLR", "DEL"},
		Identifier:    true,
	}
	if !reflect.DeepEqual(attributes.update, want) {
		t.Fatalf("command = %+v, want %+v", attributes.update, want)
	}
	checkRiderCity(t, res.Data)
}

func TestDeleteContextAttribute(t *testing.T) {
	attributes := &stubContextAttributes{}
	status, _, res := serveContextAttributes[any](t, attributes, http.MethodDelete, "/projects/checkout/attributes/9", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if attributes.delete != (domain.DeleteContextAttributeCommand{UserId: 1, ProjectId: 5, AttributeId: 9}) {
		t.Fatalf("command = %+v", attributes.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestListContextAttributeFlags(t *testing.T) {
	attributes := &stubContextAttributes{flags: []domain.FlagRef{{Id: 7, Key: "checkout", Name: "Checkout", EnvironmentId: 4, EnvironmentKey: "production"}}}
	status, _, res := serveContextAttributes[page](t, attributes, http.MethodGet, "/projects/checkout/attributes/9/flags", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	wantQuery := domain.ListContextAttributeFlagsQuery{Access: checkoutAccess, AttributeId: 9, Page: domain.PageRequest{Limit: 50}}
	if !reflect.DeepEqual(attributes.listFlags, wantQuery) {
		t.Fatalf("query = %+v, want %+v", attributes.listFlags, wantQuery)
	}
	want := []map[string]any{{"id": float64(7), "key": "checkout", "name": "Checkout", "environment_id": float64(4), "environment_key": "production"}}
	if !reflect.DeepEqual(res.Data.Items, want) || res.Data.NextCursor != nil {
		t.Fatalf("data = %+v, want %v", res.Data, want)
	}
}

func TestListContextAttributeSegments(t *testing.T) {
	attributes := &stubContextAttributes{segments: []domain.Segment{betaRiders}}
	status, _, res := serveContextAttributes[page](t, attributes, http.MethodGet, "/projects/checkout/attributes/9/segments?cursor=3&limit=10", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if attributes.listSegments != (domain.ListContextAttributeSegmentsQuery{ProjectId: 5, AttributeId: 9, Page: domain.PageRequest{Cursor: 3, Limit: 10}}) {
		t.Fatalf("query = %+v", attributes.listSegments)
	}
	if len(res.Data.Items) != 1 || res.Data.NextCursor != nil {
		t.Fatalf("data = %v, want one segment", res.Data)
	}
	checkBetaRiders(t, res.Data.Items[0])
}

func TestContextAttributes_Error(t *testing.T) {
	create := `{"path": "Rider.city", "type": "STRING"}`
	update := `{"version": 1, "type": "STRING"}`
	conflict := fmt.Errorf("%w: Rider", domain.ErrAttributePathConflict)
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
		{"list unexpected error", http.MethodGet, "/projects/checkout/attributes", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"create malformed json", http.MethodPost, "/projects/checkout/attributes", `{"path": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing path", http.MethodPost, "/projects/checkout/attributes", `{"type": "STRING"}`, nil, http.StatusBadRequest, "path and type are required", false},
		{"create missing type", http.MethodPost, "/projects/checkout/attributes", `{"path": "Rider.city"}`, nil, http.StatusBadRequest, "path and type are required", false},
		{"create allowed values not strings", http.MethodPost, "/projects/checkout/attributes", `{"path": "Rider.city", "type": "STRING", "allowed_values": [1]}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create invalid input", http.MethodPost, "/projects/checkout/attributes", create, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"create path taken", http.MethodPost, "/projects/checkout/attributes", create, domain.ErrAttributePathTaken, http.StatusConflict, domain.ErrAttributePathTaken.Error(), true},
		{"create path conflict", http.MethodPost, "/projects/checkout/attributes", create, conflict, http.StatusConflict, conflict.Error(), true},
		{"create too many", http.MethodPost, "/projects/checkout/attributes", create, domain.ErrTooManyAttributes, http.StatusConflict, domain.ErrTooManyAttributes.Error(), true},
		{"import missing sample", http.MethodPost, "/projects/checkout/attributes/import", `{}`, nil, http.StatusBadRequest, "sample is required", false},
		{"import sample not an object", http.MethodPost, "/projects/checkout/attributes/import", `{"sample": [1]}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"check missing expressions", http.MethodPost, "/projects/checkout/attributes/check", `{}`, nil, http.StatusBadRequest, "expressions is required", false},
		{"check too many", http.MethodPost, "/projects/checkout/attributes/check", `{"expressions": []}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"update invalid attribute id", http.MethodPut, "/projects/checkout/attributes/abc", update, nil, http.StatusBadRequest, "invalid attributeId", false},
		{"update missing version", http.MethodPut, "/projects/checkout/attributes/9", `{"type": "STRING"}`, nil, http.StatusBadRequest, "version and type are required", false},
		{"update missing type", http.MethodPut, "/projects/checkout/attributes/9", `{"version": 1}`, nil, http.StatusBadRequest, "version and type are required", false},
		{"update changed", http.MethodPut, "/projects/checkout/attributes/9", update, domain.ErrAttributeChanged, http.StatusConflict, domain.ErrAttributeChanged.Error(), true},
		{"update missing attribute", http.MethodPut, "/projects/checkout/attributes/9", update, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"delete invalid attribute id", http.MethodDelete, "/projects/checkout/attributes/0", "", nil, http.StatusBadRequest, "invalid attributeId", false},
		{"delete missing attribute", http.MethodDelete, "/projects/checkout/attributes/9", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"flags invalid attribute id", http.MethodGet, "/projects/checkout/attributes/x/flags", "", nil, http.StatusBadRequest, "invalid attributeId", false},
		{"flags missing attribute", http.MethodGet, "/projects/checkout/attributes/9/flags", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"segments invalid attribute id", http.MethodGet, "/projects/checkout/attributes/x/segments", "", nil, http.StatusBadRequest, "invalid attributeId", false},
		{"segments missing attribute", http.MethodGet, "/projects/checkout/attributes/9/segments", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attributes := &stubContextAttributes{err: tt.err}
			status, _, res := serveContextAttributes[any](t, attributes, tt.method, tt.path, tt.body)
			if status != tt.status || res.Error == nil || res.Error.Message != tt.message || attributes.called != tt.wantCalled {
				t.Fatalf("status = %d, error = %+v, called = %v, want %d %q called = %v", status, res.Error, attributes.called, tt.status, tt.message, tt.wantCalled)
			}
		})
	}
}
