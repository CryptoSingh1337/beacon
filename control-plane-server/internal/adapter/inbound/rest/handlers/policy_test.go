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

var (
	fullAccess = domain.PolicyDocument{Schema: domain.PolicySchema, Statements: []domain.Statement{
		{Effect: domain.ALLOW, Actions: []string{"*"}, Resources: []string{"*"}},
	}}
	editorAccess = domain.PolicyDocument{Schema: domain.PolicySchema, Statements: []domain.Statement{
		{Effect: domain.ALLOW, Actions: []string{domain.ProjectRead, domain.EnvironmentRead, domain.FlagUpdate}, Resources: []string{"project/*"}},
	}}
	viewerAccess = domain.PolicyDocument{Schema: domain.PolicySchema, Statements: []domain.Statement{
		{Effect: domain.ALLOW, Actions: []string{domain.ProjectRead, domain.EnvironmentRead}, Resources: []string{"project/*"}},
	}}
	releaseDocument = domain.PolicyDocument{Schema: domain.PolicySchema, Statements: []domain.Statement{
		{Effect: domain.ALLOW, Actions: []string{"flag:*"}, Resources: []string{"project/*/environment/production"}},
		{Effect: domain.DENY, Actions: []string{domain.FlagDelete}, Resources: []string{"project/checkout/environment/production"}},
	}}
)

const releaseJson = `{"schema": "v1", "statements": [
	{"effect": "ALLOW", "actions": ["flag:*"], "resources": ["project/*/environment/production"]},
	{"effect": "DENY", "actions": ["flag:delete"], "resources": ["project/checkout/environment/production"]}
]}`

var release = domain.Policy{
	Id:          12,
	ProjectId:   new(uint64(5)),
	Name:        "Release",
	Description: new("Ship flags to production"),
	Document:    releaseDocument,
	Version:     3,
	CreatedAt:   time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
}

type stubPolicies struct {
	err      error
	called   bool
	policies []domain.Policy
	list     domain.ListPoliciesQuery
	create   domain.CreatePolicyCommand
	update   domain.UpdatePolicyCommand
	delete   domain.DeletePolicyCommand
}

func (s *stubPolicies) ListPolicies(_ context.Context, query domain.ListPoliciesQuery) (domain.Page[domain.Policy], error) {
	s.called, s.list = true, query
	return domain.Page[domain.Policy]{Items: s.policies}, s.err
}

func (s *stubPolicies) CreatePolicy(_ context.Context, command domain.CreatePolicyCommand) (domain.Policy, error) {
	s.called, s.create = true, command
	return release, s.err
}

func (s *stubPolicies) UpdatePolicy(_ context.Context, command domain.UpdatePolicyCommand) (domain.Policy, error) {
	s.called, s.update = true, command
	return release, s.err
}

func (s *stubPolicies) DeletePolicy(_ context.Context, command domain.DeletePolicyCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func servePolicies[T any](t *testing.T, policies *stubPolicies, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewPolicyHandler(policies)
	e := echo.New()
	e.GET("/projects/:projectKey/policies", h.List, signedIn, inProject)
	e.POST("/projects/:projectKey/policies", h.Create, signedIn, inProject)
	e.PUT("/projects/:projectKey/policies/:policyId", h.Update, signedIn, inProject)
	e.DELETE("/projects/:projectKey/policies/:policyId", h.Delete, signedIn, inProject)
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkRelease(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"id":          float64(12),
		"project_id":  float64(5),
		"name":        "Release",
		"description": "Ship flags to production",
		"document": map[string]any{
			"schema": "v1",
			"statements": []any{
				map[string]any{"effect": "ALLOW", "actions": []any{"flag:*"}, "resources": []any{"project/*/environment/production"}},
				map[string]any{"effect": "DENY", "actions": []any{domain.FlagDelete}, "resources": []any{"project/checkout/environment/production"}},
			},
		},
		"version":    float64(3),
		"created_at": "2026-10-20T00:00:00Z",
		"updated_at": nil,
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListPolicies(t *testing.T) {
	builtIn := domain.Policy{Id: 1, Name: "Full access", Document: fullAccess, Version: 1}
	policies := &stubPolicies{policies: []domain.Policy{builtIn, release}}
	status, _, res := servePolicies[page](t, policies, http.MethodGet, "/projects/checkout/policies", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if policies.list != (domain.ListPoliciesQuery{ProjectId: 5, Page: domain.PageRequest{Limit: 50}}) {
		t.Fatalf("query = %+v", policies.list)
	}
	if len(res.Data.Items) != 2 {
		t.Fatalf("data = %v, want two policies", res.Data)
	}
	if res.Data.Items[0]["id"] != float64(1) || res.Data.Items[0]["project_id"] != nil || res.Data.Items[0]["description"] != nil {
		t.Fatalf("built-in policy = %v, want id 1 with no project or description", res.Data.Items[0])
	}
	checkRelease(t, res.Data.Items[1])

	_, body, _ := servePolicies[any](t, &stubPolicies{}, http.MethodGet, "/projects/checkout/policies", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestCreatePolicy(t *testing.T) {
	policies := &stubPolicies{}
	body := `{"name": "Release", "description": "Ship flags to production", "document": ` + releaseJson + `}`
	status, _, res := servePolicies[map[string]any](t, policies, http.MethodPost, "/projects/checkout/policies", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.CreatePolicyCommand{
		UserId:      1,
		ProjectId:   5,
		ProjectKey:  "checkout",
		Name:        "Release",
		Description: new("Ship flags to production"),
		Document:    releaseDocument,
	}
	if !reflect.DeepEqual(policies.create, want) {
		t.Fatalf("command = %+v, want %+v", policies.create, want)
	}
	checkRelease(t, res.Data)
}

func TestUpdatePolicy(t *testing.T) {
	policies := &stubPolicies{}
	body := `{"version": 2, "name": "Release", "document": ` + releaseJson + `}`
	status, _, res := servePolicies[map[string]any](t, policies, http.MethodPut, "/projects/checkout/policies/12", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.UpdatePolicyCommand{
		UserId:     1,
		ProjectId:  5,
		ProjectKey: "checkout",
		PolicyId:   12,
		Version:    2,
		Name:       "Release",
		Document:   releaseDocument,
	}
	if !reflect.DeepEqual(policies.update, want) {
		t.Fatalf("command = %+v, want %+v", policies.update, want)
	}
	checkRelease(t, res.Data)
}

func TestDeletePolicy(t *testing.T) {
	policies := &stubPolicies{}
	status, _, res := servePolicies[any](t, policies, http.MethodDelete, "/projects/checkout/policies/12", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if policies.delete != (domain.DeletePolicyCommand{UserId: 1, ProjectId: 5, PolicyId: 12}) {
		t.Fatalf("command = %+v", policies.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestPolicies_Error(t *testing.T) {
	document := `{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["*"], "resources": ["*"]}]}`
	notAction := `{"schema": "v1", "statements": [{"effect": "ALLOW", "NotAction": ["*"], "resources": ["*"]}]}`
	condition := `{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["*"], "resources": ["*"], "condition": {}}]}`
	builtIn := fmt.Errorf("%w: built-in policies are read-only", domain.ErrForbidden)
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
		{"list unexpected error", http.MethodGet, "/projects/checkout/policies", "", errors.New("pg: connection refused"), http.StatusInternalServerError, "internal server error", true},
		{"create malformed json", http.MethodPost, "/projects/checkout/policies", `{"name": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"create missing name", http.MethodPost, "/projects/checkout/policies", `{"document": ` + document + `}`, nil, http.StatusBadRequest, "name and document are required", false},
		{"create missing document", http.MethodPost, "/projects/checkout/policies", `{"name": "Release"}`, nil, http.StatusBadRequest, "name and document are required", false},
		{"create unknown statement key", http.MethodPost, "/projects/checkout/policies", `{"name": "Release", "document": ` + notAction + `}`, nil, http.StatusBadRequest, `invalid document: json: unknown field "NotAction"`, false},
		{"create condition", http.MethodPost, "/projects/checkout/policies", `{"name": "Release", "document": ` + condition + `}`, nil, http.StatusBadRequest, `invalid document: json: unknown field "condition"`, false},
		{"create document not an object", http.MethodPost, "/projects/checkout/policies", `{"name": "Release", "document": "v1"}`, nil, http.StatusBadRequest, "invalid document: json: cannot unmarshal string into Go value of type handlers.PolicyDocumentBody", false},
		{"create invalid input", http.MethodPost, "/projects/checkout/policies", `{"name": "Release", "document": ` + document + `}`, domain.ErrInvalidInput, http.StatusBadRequest, domain.ErrInvalidInput.Error(), true},
		{"create name taken", http.MethodPost, "/projects/checkout/policies", `{"name": "Release", "document": ` + document + `}`, domain.ErrPolicyNameTaken, http.StatusConflict, domain.ErrPolicyNameTaken.Error(), true},
		{"update invalid policy id", http.MethodPut, "/projects/checkout/policies/abc", `{"version": 1, "name": "Release", "document": ` + document + `}`, nil, http.StatusBadRequest, "invalid policyId", false},
		{"update missing version", http.MethodPut, "/projects/checkout/policies/12", `{"name": "Release", "document": ` + document + `}`, nil, http.StatusBadRequest, "version, name and document are required", false},
		{"update unknown document key", http.MethodPut, "/projects/checkout/policies/12", `{"version": 1, "name": "Release", "document": {"schema": "v1", "statements": [], "version": "2012-10-17"}}`, nil, http.StatusBadRequest, `invalid document: json: unknown field "version"`, false},
		{"update changed", http.MethodPut, "/projects/checkout/policies/12", `{"version": 1, "name": "Release", "document": ` + document + `}`, domain.ErrPolicyChanged, http.StatusConflict, domain.ErrPolicyChanged.Error(), true},
		{"update built-in", http.MethodPut, "/projects/checkout/policies/1", `{"version": 1, "name": "Release", "document": ` + document + `}`, builtIn, http.StatusForbidden, builtIn.Error(), true},
		{"update another project's policy", http.MethodPut, "/projects/checkout/policies/40", `{"version": 1, "name": "Release", "document": ` + document + `}`, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"delete invalid policy id", http.MethodDelete, "/projects/checkout/policies/0", "", nil, http.StatusBadRequest, "invalid policyId", false},
		{"delete built-in", http.MethodDelete, "/projects/checkout/policies/1", "", builtIn, http.StatusForbidden, builtIn.Error(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policies := &stubPolicies{err: tt.err}
			status, _, res := servePolicies[any](t, policies, tt.method, tt.path, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if policies.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", policies.called, tt.wantCalled)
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
