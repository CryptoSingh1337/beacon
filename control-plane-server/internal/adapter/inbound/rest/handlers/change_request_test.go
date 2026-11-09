package handlers

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var pendingRequest = domain.ChangeRequestWithActors{
	ChangeRequest: domain.ChangeRequest{
		Id:            9,
		ProjectId:     5,
		EnvironmentId: new(uint64(4)),
		Type:          domain.ChangeRequestFlagPatch,
		Status:        domain.ChangeRequestPending,
		TargetName:    "dark",
		Change: domain.ChangeRequestChange{
			Schema:  domain.ChangeRequestSchema,
			FlagId:  7,
			Version: 3,
			Enabled: new(true),
			Before:  &domain.FlagPatch{Enabled: new(false)},
		},
		CreatedBy: 3,
		CreatedAt: time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC),
	},
	Author: domain.AuditActor{UserId: 3, Name: "Ben", Email: "ben@example.com", Image: "https://example.com/ben.png"},
}

type stubChangeRequests struct {
	err     error
	called  bool
	list    domain.ListChangeRequestsQuery
	get     domain.GetChangeRequestQuery
	approve domain.ApproveChangeRequestCommand
	close   domain.CloseChangeRequestCommand
	result  domain.ChangeRequestWithActors
}

func (s *stubChangeRequests) ListChangeRequests(_ context.Context, query domain.ListChangeRequestsQuery) (domain.Page[domain.ChangeRequestWithActors], error) {
	s.called, s.list = true, query
	return domain.Page[domain.ChangeRequestWithActors]{Items: []domain.ChangeRequestWithActors{pendingRequest}, NextCursor: new(uint64(9))}, s.err
}

func (s *stubChangeRequests) GetChangeRequest(_ context.Context, query domain.GetChangeRequestQuery) (domain.ChangeRequestWithActors, error) {
	s.called, s.get = true, query
	return pendingRequest, s.err
}

func (s *stubChangeRequests) ApproveChangeRequest(_ context.Context, command domain.ApproveChangeRequestCommand) (domain.ChangeRequestWithActors, error) {
	s.called, s.approve = true, command
	return s.result, s.err
}

func (s *stubChangeRequests) CloseChangeRequest(_ context.Context, command domain.CloseChangeRequestCommand) (domain.ChangeRequestWithActors, error) {
	s.called, s.close = true, command
	return s.result, s.err
}

func serveChangeRequests[T any](t *testing.T, requests *stubChangeRequests, method string, path string) (int, string, result[T]) {
	t.Helper()
	h := NewChangeRequestHandler(requests)
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler
	access := withAccess(ownerAccess)
	e.GET("/projects/:projectKey/change-requests", h.List, signedIn, inProject, access)
	e.GET("/projects/:projectKey/change-requests/:changeRequestId", h.Get, signedIn, inProject, access)
	e.POST("/projects/:projectKey/change-requests/:changeRequestId/approve", h.Approve, signedIn, inProject, access)
	e.POST("/projects/:projectKey/change-requests/:changeRequestId/close", h.Close, signedIn, inProject, access)
	return serve[T](t, e, jsonRequest(method, path, ""))
}

func checkPendingRequest(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"id":             float64(9),
		"project_id":     float64(5),
		"environment_id": float64(4),
		"type":           "FLAG_PATCH",
		"status":         "PENDING",
		"target_name":    "dark",
		"change": map[string]any{
			"schema":  "v1",
			"flag_id": float64(7),
			"version": float64(3),
			"enabled": true,
			"before":  map[string]any{"enabled": false},
		},
		"created_by": map[string]any{"user_id": float64(3), "name": "Ben", "email": "ben@example.com", "image": "https://example.com/ben.png"},
		"updated_by": nil,
		"created_at": "2026-11-09T00:00:00Z",
		"updated_at": nil,
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %+v, want %+v", data, want)
	}
}

func TestListChangeRequests(t *testing.T) {
	requests := &stubChangeRequests{}
	status, _, res := serveChangeRequests[PageResponse[map[string]any]](t, requests, http.MethodGet, "/projects/checkout/change-requests?status=PENDING&environment_id=4&limit=10&cursor=20")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.ListChangeRequestsQuery{Access: ownerAccess, Status: domain.ChangeRequestPending, EnvironmentId: new(uint64(4)), Page: domain.PageRequest{Cursor: 20, Limit: 10}}
	if !reflect.DeepEqual(requests.list, want) {
		t.Fatalf("query = %+v, want %+v", requests.list, want)
	}
	if len(res.Data.Items) != 1 || res.Data.NextCursor == nil || *res.Data.NextCursor != 9 {
		t.Fatalf("data = %+v, want one item and the cursor", res.Data)
	}
	checkPendingRequest(t, res.Data.Items[0])
}

func TestListChangeRequests_Invalid(t *testing.T) {
	for _, path := range []string{
		"/projects/checkout/change-requests?status=DRAFT",
		"/projects/checkout/change-requests?environment_id=abc",
		"/projects/checkout/change-requests?limit=500",
	} {
		t.Run(path, func(t *testing.T) {
			requests := &stubChangeRequests{}
			status, _, _ := serveChangeRequests[any](t, requests, http.MethodGet, path)
			if status != http.StatusBadRequest || requests.called {
				t.Fatalf("status = %d, called = %v, want 400 and no call", status, requests.called)
			}
		})
	}
}

func TestGetChangeRequest(t *testing.T) {
	requests := &stubChangeRequests{}
	status, _, res := serveChangeRequests[map[string]any](t, requests, http.MethodGet, "/projects/checkout/change-requests/9")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if want := (domain.GetChangeRequestQuery{Access: ownerAccess, ChangeRequestId: 9}); !reflect.DeepEqual(requests.get, want) {
		t.Fatalf("query = %+v, want %+v", requests.get, want)
	}
	checkPendingRequest(t, res.Data)
}

func TestApproveChangeRequest(t *testing.T) {
	applied := pendingRequest
	applied.Status = domain.ChangeRequestApplied
	applied.UpdatedBy = new(uint64(1))
	applied.Resolver = &domain.AuditActor{UserId: 1, Name: "Alice"}
	requests := &stubChangeRequests{result: applied}
	status, _, res := serveChangeRequests[map[string]any](t, requests, http.MethodPost, "/projects/checkout/change-requests/9/approve")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if want := (domain.ApproveChangeRequestCommand{UserId: 1, Access: ownerAccess, ChangeRequestId: 9}); !reflect.DeepEqual(requests.approve, want) {
		t.Fatalf("command = %+v, want %+v", requests.approve, want)
	}
	resolver, _ := res.Data["updated_by"].(map[string]any)
	if res.Data["status"] != "APPLIED" || resolver["name"] != "Alice" {
		t.Fatalf("data = %+v, want an applied request approved by Alice", res.Data)
	}
}

func TestCloseChangeRequest(t *testing.T) {
	closed := pendingRequest
	closed.Status = domain.ChangeRequestClosed
	requests := &stubChangeRequests{result: closed}
	status, _, res := serveChangeRequests[map[string]any](t, requests, http.MethodPost, "/projects/checkout/change-requests/9/close")
	if status != http.StatusOK || res.Data["status"] != "CLOSED" {
		t.Fatalf("status = %d, data = %+v, want a closed request", status, res.Data)
	}
	if want := (domain.CloseChangeRequestCommand{UserId: 1, Access: ownerAccess, ChangeRequestId: 9}); !reflect.DeepEqual(requests.close, want) {
		t.Fatalf("command = %+v, want %+v", requests.close, want)
	}
}

func TestChangeRequests_Error(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"own request", fmt.Errorf("%w: you can't approve your own change request", domain.ErrForbidden), http.StatusForbidden},
		{"forbidden", domain.ErrForbidden, http.StatusForbidden},
		{"not found", domain.ErrNotFound, http.StatusNotFound},
		{"not pending", domain.ErrChangeRequestNotPending, http.StatusConflict},
		{"flag changed", domain.ErrFlagChanged, http.StatusConflict},
		{"segment changed", domain.ErrSegmentChanged, http.StatusConflict},
		{"no longer valid", domain.ErrInvalidInput, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := &stubChangeRequests{err: tt.err}
			status, _, _ := serveChangeRequests[any](t, requests, http.MethodPost, "/projects/checkout/change-requests/9/approve")
			if status != tt.want {
				t.Fatalf("status = %d, want %d", status, tt.want)
			}
		})
	}
}

func TestFlagWrites_AnswerAcceptedWhenARequestIsRaised(t *testing.T) {
	flag := "/projects/checkout/environments/4/flags/7"
	environment := "/projects/checkout/environments/4/flags"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create", http.MethodPost, environment, `{"key": "dark", "name": "Dark", "type": "BOOLEAN"}`},
		{"update", http.MethodPut, flag, `{"version": 3, "name": "Dark", "rules": [], "starts_at": "2026-11-09T00:00:00Z"}`},
		{"patch enabled", http.MethodPatch, flag, `{"enabled": true}`},
		{"patch tags", http.MethodPatch, flag, `{"tags": ["web"]}`},
		{"patch temporary", http.MethodPatch, flag, `{"temporary": false}`},
		{"restore", http.MethodPost, flag + "/versions/2/restore", `{"version": 3}`},
		{"archive", http.MethodPost, environment + "/archive", `{"flag_ids": [7]}`},
		{"unarchive", http.MethodPost, environment + "/unarchive", `{"flag_ids": [7]}`},
		{"promote", http.MethodPost, environment + "/promote", `{"source_environment_id": 1, "flags": [{"key": "dark", "version": 1}]}`},
		{"delete", http.MethodDelete, flag, ``},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flags := &stubFlags{request: &pendingRequest}
			status, _, res := serveFlags[map[string]any](t, flags, tt.method, tt.path, tt.body)
			if status != http.StatusAccepted {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusAccepted, res.Error)
			}
			checkPendingRequest(t, res.Data)
		})
	}
}

func TestUpdateSegment_AnswersAcceptedWhenARequestIsRaised(t *testing.T) {
	segments := &stubSegments{request: &pendingRequest}
	status, _, res := serveSegments[map[string]any](t, segments, http.MethodPut, "/projects/checkout/segments/7", `{"version": 1, "name": "Beta", "expression": "Rider.beta == true"}`)
	if status != http.StatusAccepted {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusAccepted, res.Error)
	}
	checkPendingRequest(t, res.Data)
}

func TestSetEnvironmentProtection(t *testing.T) {
	environments := &stubEnvironments{}
	status, _, res := serveEnvironments[map[string]any](t, environments, http.MethodPut, "/projects/checkout/environment-protection", `{"environment_id": 4, "protected": true}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if want := (domain.SetEnvironmentProtectionCommand{UserId: 1, ProjectId: 5, EnvironmentId: 4, Protected: true}); environments.protection != want {
		t.Fatalf("command = %+v, want %+v", environments.protection, want)
	}
	if res.Data["protected"] != true {
		t.Fatalf("data = %+v, want protected", res.Data)
	}
}

func TestSetEnvironmentProtection_Invalid(t *testing.T) {
	for _, body := range []string{`{"protected": true}`, `{"environment_id": 4}`, `{"environment_id": 18446744073709551615, "protected": true}`, `nope`} {
		t.Run(body, func(t *testing.T) {
			environments := &stubEnvironments{}
			status, _, _ := serveEnvironments[any](t, environments, http.MethodPut, "/projects/checkout/environment-protection", body)
			if status != http.StatusBadRequest || environments.called {
				t.Fatalf("status = %d, called = %v, want 400 and no call", status, environments.called)
			}
		})
	}
}

func TestDeleteEnvironment_Protected(t *testing.T) {
	status, _, res := serveEnvironments[any](t, &stubEnvironments{err: domain.ErrEnvironmentProtected}, http.MethodDelete, "/projects/checkout/environments/4", "")
	if status != http.StatusConflict {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusConflict, res.Error)
	}
}
