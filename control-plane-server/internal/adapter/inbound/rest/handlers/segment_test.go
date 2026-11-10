package handlers

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var betaRiders = domain.Segment{
	Id:          7,
	ProjectId:   5,
	Key:         "beta-riders",
	Name:        "Beta riders",
	Description: new("Riders in the beta"),
	Expression:  `Rider.beta == true`,
	Version:     2,
	CreatedAt:   time.Date(2026, 11, 7, 0, 0, 0, 0, time.UTC),
}

type stubSegments struct {
	err      error
	request  *domain.ChangeRequestWithActors
	called   bool
	segments []domain.Segment
	flags    []domain.FlagRef
	list     domain.ListSegmentsQuery
	create   domain.CreateSegmentCommand
	update   domain.UpdateSegmentCommand
	delete   domain.DeleteSegmentCommand
	listed   domain.ListSegmentFlagsQuery
}

func (s *stubSegments) ListSegments(_ context.Context, query domain.ListSegmentsQuery) (domain.Page[domain.Segment], error) {
	s.called, s.list = true, query
	return domain.Page[domain.Segment]{Items: s.segments}, s.err
}

func (s *stubSegments) CreateSegment(_ context.Context, command domain.CreateSegmentCommand) (domain.Segment, error) {
	s.called, s.create = true, command
	return betaRiders, s.err
}

func (s *stubSegments) UpdateSegment(_ context.Context, command domain.UpdateSegmentCommand) (domain.Segment, *domain.ChangeRequestWithActors, error) {
	s.called, s.update = true, command
	return betaRiders, s.request, s.err
}

func (s *stubSegments) DeleteSegment(_ context.Context, command domain.DeleteSegmentCommand) error {
	s.called, s.delete = true, command
	return s.err
}

func (s *stubSegments) ListSegmentFlags(_ context.Context, query domain.ListSegmentFlagsQuery) (domain.Page[domain.FlagRef], error) {
	s.called, s.listed = true, query
	return domain.Page[domain.FlagRef]{Items: s.flags, NextCursor: new(uint64(3))}, s.err
}

func serveSegments[T any](t *testing.T, segments *stubSegments, method string, path string, body string) (int, string, result[T]) {
	t.Helper()
	h := NewSegmentHandler(segments)
	e := echo.New()
	e.GET("/projects/:projectKey/segments", h.List, signedIn, inProject)
	e.POST("/projects/:projectKey/segments", h.Create, signedIn, inProject)
	e.PUT("/projects/:projectKey/segments/:segmentId", h.Update, signedIn, inProject)
	e.DELETE("/projects/:projectKey/segments/:segmentId", h.Delete, signedIn, inProject)
	e.GET("/projects/:projectKey/segments/:segmentId/flags", h.ListFlags, signedIn, inProject, withAccess(checkoutAccess))
	return serve[T](t, e, jsonRequest(method, path, body))
}

func checkBetaRiders(t *testing.T, data map[string]any) {
	t.Helper()
	want := map[string]any{
		"id":          float64(7),
		"project_id":  float64(5),
		"key":         "beta-riders",
		"name":        "Beta riders",
		"description": "Riders in the beta",
		"expression":  "Rider.beta == true",
		"version":     float64(2),
		"created_at":  "2026-11-07T00:00:00Z",
		"updated_at":  nil,
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatalf("data = %v, want %v", data, want)
	}
}

func TestListSegments(t *testing.T) {
	segments := &stubSegments{segments: []domain.Segment{betaRiders}}
	status, _, res := serveSegments[page](t, segments, http.MethodGet, "/projects/checkout/segments?cursor=3&limit=10", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if segments.list != (domain.ListSegmentsQuery{ProjectId: 5, Page: domain.PageRequest{Cursor: 3, Limit: 10}}) {
		t.Fatalf("query = %+v", segments.list)
	}
	if len(res.Data.Items) != 1 {
		t.Fatalf("data = %v, want one segment", res.Data)
	}
	checkBetaRiders(t, res.Data.Items[0])

	_, body, _ := serveSegments[any](t, &stubSegments{}, http.MethodGet, "/projects/checkout/segments", "")
	if !strings.Contains(body, `"data":{"items":[],"next_cursor":null}`) {
		t.Fatalf("body = %s, want an empty page", body)
	}
}

func TestCreateSegment(t *testing.T) {
	segments := &stubSegments{}
	body := `{"key": "beta-riders", "name": "Beta riders", "description": "Riders in the beta", "expression": "Rider.beta == true"}`
	status, _, res := serveSegments[map[string]any](t, segments, http.MethodPost, "/projects/checkout/segments", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusCreated, res.Error)
	}
	want := domain.CreateSegmentCommand{UserId: 1, ProjectId: 5, Key: "beta-riders", Name: "Beta riders", Description: new("Riders in the beta"), Expression: "Rider.beta == true"}
	if !reflect.DeepEqual(segments.create, want) {
		t.Fatalf("command = %+v, want %+v", segments.create, want)
	}
	checkBetaRiders(t, res.Data)
}

func TestUpdateSegment(t *testing.T) {
	segments := &stubSegments{}
	body := `{"version": 1, "name": "Beta", "expression": "Rider.beta == true and Rider.age > 18"}`
	status, _, res := serveSegments[map[string]any](t, segments, http.MethodPut, "/projects/checkout/segments/7", body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	want := domain.UpdateSegmentCommand{UserId: 1, ProjectId: 5, SegmentId: 7, Version: 1, Name: "Beta", Expression: "Rider.beta == true and Rider.age > 18"}
	if !reflect.DeepEqual(segments.update, want) {
		t.Fatalf("command = %+v, want %+v", segments.update, want)
	}
	checkBetaRiders(t, res.Data)
}

func TestDeleteSegment(t *testing.T) {
	segments := &stubSegments{}
	status, _, res := serveSegments[any](t, segments, http.MethodDelete, "/projects/checkout/segments/7", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	if segments.delete != (domain.DeleteSegmentCommand{UserId: 1, ProjectId: 5, SegmentId: 7}) {
		t.Fatalf("command = %+v", segments.delete)
	}
	if res.Data != nil || res.Error != nil {
		t.Fatalf("response = %+v, want no data and no error", res)
	}
}

func TestListSegmentFlags(t *testing.T) {
	segments := &stubSegments{flags: []domain.FlagRef{{Id: 3, Key: "checkout", Name: "Checkout", EnvironmentId: 1, EnvironmentKey: "staging"}}}
	status, raw, res := serveSegments[page](t, segments, http.MethodGet, "/projects/checkout/segments/9/flags", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
	}
	wantQuery := domain.ListSegmentFlagsQuery{Access: checkoutAccess, SegmentId: 9, Page: domain.PageRequest{Limit: 50}}
	if !reflect.DeepEqual(segments.listed, wantQuery) {
		t.Fatalf("query = %+v, want %+v", segments.listed, wantQuery)
	}
	if !strings.Contains(raw, `"items":[{"id":3,"key":"checkout","name":"Checkout","environment_id":1,"environment_key":"staging"}],"next_cursor":3`) {
		t.Fatalf("body = %s, want the flag and the cursor", raw)
	}
}

func TestSegments_Error(t *testing.T) {
	create := `{"key": "beta-riders", "name": "Beta riders", "expression": "Rider.beta == true"}`
	update := `{"version": 1, "name": "Beta riders", "expression": "Rider.beta == true"}`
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
		{"list invalid limit", http.MethodGet, "/projects/checkout/segments?limit=0", "", nil, http.StatusBadRequest, "invalid input: limit must be between 1 and 100", false},
		{"create missing expression", http.MethodPost, "/projects/checkout/segments", `{"key": "beta", "name": "Beta"}`, nil, http.StatusBadRequest, "key, name and expression are required", false},
		{"create missing key", http.MethodPost, "/projects/checkout/segments", `{"name": "Beta", "expression": "x == 1"}`, nil, http.StatusBadRequest, "key, name and expression are required", false},
		{"create invalid body", http.MethodPost, "/projects/checkout/segments", `{"key": 1}`, nil, http.StatusBadRequest, "invalid request body", false},
		{"create invalid rule", http.MethodPost, "/projects/checkout/segments", create, domain.ErrInvalidRule, http.StatusBadRequest, domain.ErrInvalidRule.Error(), true},
		{"create key taken", http.MethodPost, "/projects/checkout/segments", create, domain.ErrSegmentKeyTaken, http.StatusConflict, domain.ErrSegmentKeyTaken.Error(), true},
		{"update missing version", http.MethodPut, "/projects/checkout/segments/7", create, nil, http.StatusBadRequest, "version, name and expression are required", false},
		{"update non-numeric id", http.MethodPut, "/projects/checkout/segments/beta", update, nil, http.StatusBadRequest, "invalid segmentId", false},
		{"update changed", http.MethodPut, "/projects/checkout/segments/7", update, domain.ErrSegmentChanged, http.StatusConflict, domain.ErrSegmentChanged.Error(), true},
		{"update pending", http.MethodPut, "/projects/checkout/segments/7", update, fmt.Errorf("beta: %w (#12)", domain.ErrChangeRequestPending), http.StatusConflict, "beta: a change request is already pending (#12)", true},
		{"update missing", http.MethodPut, "/projects/checkout/segments/7", update, domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"delete in use", http.MethodDelete, "/projects/checkout/segments/7", "", domain.ErrSegmentInUse, http.StatusConflict, domain.ErrSegmentInUse.Error(), true},
		{"delete missing", http.MethodDelete, "/projects/checkout/segments/7", "", domain.ErrNotFound, http.StatusNotFound, domain.ErrNotFound.Error(), true},
		{"flags non-numeric id", http.MethodGet, "/projects/checkout/segments/beta/flags", "", nil, http.StatusBadRequest, "invalid segmentId", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments := &stubSegments{err: tt.err}
			status, _, res := serveSegments[any](t, segments, tt.method, tt.path, tt.body)
			if status != tt.status || res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("status = %d, error = %+v, want %d %q", status, res.Error, tt.status, tt.message)
			}
			if segments.called != tt.wantCalled {
				t.Fatalf("service called = %v, want %v", segments.called, tt.wantCalled)
			}
		})
	}
}
