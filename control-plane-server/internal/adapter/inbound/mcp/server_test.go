package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type recordedRequest struct {
	method     string
	target     string
	header     http.Header
	body       string
	inToolCall bool
}

type fakeApi struct {
	mu       sync.Mutex
	status   int
	response string
	requests []recordedRequest
}

func (f *fakeApi) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, recordedRequest{method: r.Method, target: r.RequestURI, header: r.Header.Clone(), body: string(body), inToolCall: InToolCall(r.Context())})
	w.WriteHeader(f.status)
	_, _ = io.WriteString(w, f.response)
}

func (f *fakeApi) recorded() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

type withAuthorization struct{}

func (withAuthorization) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer bcn_u_secret")
	return http.DefaultTransport.RoundTrip(r)
}

func connect(t *testing.T, api http.Handler) *sdk.ClientSession {
	t.Helper()
	handler := NewHandler(api, "X-API-Version")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-1")
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1.0"}, nil)
	transport := &sdk.StreamableClientTransport{Endpoint: server.URL, HTTPClient: &http.Client{Transport: withAuthorization{}}, DisableStandaloneSSE: true}
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func callTool(t *testing.T, session *sdk.ClientSession, name string, arguments any) *sdk.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return result
}

func resultText(t *testing.T, result *sdk.CallToolResult) string {
	t.Helper()
	if len(result.Content) != 1 {
		t.Fatalf("content = %+v, want one item", result.Content)
	}
	text, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("content = %T, want text", result.Content[0])
	}
	return text.Text
}

func sameJson(t *testing.T, got, want string) bool {
	t.Helper()
	if got == "" || want == "" {
		return got == want
	}
	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("body %q isn't JSON: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want %q isn't JSON: %v", want, err)
	}
	return reflect.DeepEqual(gotValue, wantValue)
}

func TestNewHandler_ListsTheTools(t *testing.T) {
	session := connect(t, &fakeApi{status: http.StatusOK})

	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	var names, readOnly, destructive []string
	for _, tool := range result.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
			t.Errorf("%s annotations = %+v, want a closed world", tool.Name, tool.Annotations)
			continue
		}
		if tool.Annotations.ReadOnlyHint {
			readOnly = append(readOnly, tool.Name)
		} else if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
			destructive = append(destructive, tool.Name)
		}
	}
	slices.Sort(names)
	slices.Sort(readOnly)
	slices.Sort(destructive)

	wantNames := []string{
		"archive_flags", "check_rules", "compare_flags", "create_flag", "delete_flag", "get_change_request", "get_flag",
		"get_project", "list_attributes", "list_change_requests", "list_environments", "list_flag_tags",
		"list_flag_versions", "list_flags", "list_projects", "list_rollout_strategies", "list_segments", "patch_flag",
		"promote_flags", "restore_flag_version", "test_flag", "unarchive_flags", "update_flag",
	}
	wantReadOnly := []string{
		"check_rules", "compare_flags", "get_change_request", "get_flag", "get_project", "list_attributes",
		"list_change_requests", "list_environments", "list_flag_tags", "list_flag_versions", "list_flags",
		"list_projects", "list_rollout_strategies", "list_segments", "test_flag",
	}
	wantDestructive := []string{"delete_flag", "promote_flags", "restore_flag_version", "update_flag"}
	if !slices.Equal(names, wantNames) {
		t.Errorf("tools = %v, want %v", names, wantNames)
	}
	if !slices.Equal(readOnly, wantReadOnly) {
		t.Errorf("read-only tools = %v, want %v", readOnly, wantReadOnly)
	}
	if !slices.Equal(destructive, wantDestructive) {
		t.Errorf("destructive tools = %v, want %v", destructive, wantDestructive)
	}
}

func TestNewHandler_CallsTheToolsRoute(t *testing.T) {
	const environment = "/projects/checkout/environments/2"
	const flag = environment + "/flags/7"
	tests := []struct {
		tool      string
		arguments map[string]any
		method    string
		target    string
		body      string
	}{
		{"list_projects", map[string]any{"cursor": 50, "limit": 10}, http.MethodGet, "/projects?cursor=50&limit=10", ""},
		{"get_project", map[string]any{"project_key": "checkout"}, http.MethodGet, "/projects/checkout", ""},
		{"list_environments", map[string]any{"project_key": "checkout"}, http.MethodGet, "/projects/checkout/environments", ""},
		{"list_attributes", map[string]any{"project_key": "checkout", "limit": 100}, http.MethodGet, "/projects/checkout/attributes?limit=100", ""},
		{"list_segments", map[string]any{"project_key": "checkout"}, http.MethodGet, "/projects/checkout/segments", ""},
		{"list_rollout_strategies", map[string]any{"project_key": "checkout"}, http.MethodGet, "/projects/checkout/rollout-strategies", ""},
		{"list_change_requests", map[string]any{"project_key": "checkout", "status": "PENDING", "environment_id": 2, "limit": 10}, http.MethodGet,
			"/projects/checkout/change-requests?environment_id=2&limit=10&status=PENDING", ""},
		{"get_change_request", map[string]any{"project_key": "checkout", "change_request_id": 9}, http.MethodGet, "/projects/checkout/change-requests/9", ""},
		{"check_rules", map[string]any{"project_key": "checkout", "expressions": []string{"Rider.age > 20"}},
			http.MethodPost, "/projects/checkout/attributes/check", `{"expressions": ["Rider.age > 20"]}`},
		{"list_flags", map[string]any{"project_key": "checkout", "environment_id": 2, "q": "checkout", "tags": []string{"web", "pricing"}, "archived": true},
			http.MethodGet, environment + "/flags?archived=true&q=checkout&tag=web&tag=pricing", ""},
		{"list_flag_tags", map[string]any{"project_key": "checkout", "environment_id": 2}, http.MethodGet, environment + "/flag-tags", ""},
		{"get_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7}, http.MethodGet, flag, ""},
		{"list_flag_versions", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7, "cursor": 3},
			http.MethodGet, flag + "/versions?cursor=3", ""},
		{"test_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7, "data": map[string]any{"Rider": map[string]any{"age": 40}}},
			http.MethodPost, flag + "/test", `{"data": {"Rider": {"age": 40}}}`},
		{"compare_flags", map[string]any{"project_key": "checkout", "environment_id": 2, "source_environment_id": 1, "differs": true},
			http.MethodGet, environment + "/flags/compare?differs=true&source_environment_id=1", ""},
		{"create_flag", map[string]any{
			"project_key": "checkout", "environment_id": 2, "key": "new-checkout", "name": "New checkout", "type": "BOOLEAN",
			"rules":   []map[string]any{{"expression": "Rider.age > 20", "value": true}, {"value": false}},
			"rollout": map[string]any{"type": "PERCENTAGE", "config": map[string]any{"schema": "v1", "attribute": "Rider.id", "percentage": 25}},
		}, http.MethodPost, environment + "/flags", `{"key": "new-checkout", "name": "New checkout", "type": "BOOLEAN",
			"rules": [{"expression": "Rider.age > 20", "value": true}, {"value": false}],
			"rollout": {"type": "PERCENTAGE", "config": {"schema": "v1", "attribute": "Rider.id", "percentage": 25}}}`},
		{"update_flag", map[string]any{
			"project_key": "checkout", "environment_id": 2, "flag_id": 7, "version": 3, "name": "New checkout",
			"rules": []any{}, "starts_at": "2026-11-08T09:00:00Z",
		}, http.MethodPut, flag, `{"version": 3, "name": "New checkout", "rules": [], "starts_at": "2026-11-08T09:00:00Z"}`},
		{"patch_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7, "enabled": false, "tags": []string{}},
			http.MethodPatch, flag, `{"enabled": false, "tags": []}`},
		{"restore_flag_version", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7, "version": 1, "current_version": 4},
			http.MethodPost, flag + "/versions/1/restore", `{"version": 4}`},
		{"archive_flags", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_ids": []int{7, 9}},
			http.MethodPost, environment + "/flags/archive", `{"flag_ids": [7, 9]}`},
		{"unarchive_flags", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_ids": []int{7}},
			http.MethodPost, environment + "/flags/unarchive", `{"flag_ids": [7]}`},
		{"promote_flags", map[string]any{
			"project_key": "checkout", "environment_id": 2, "source_environment_id": 1,
			"flags": []map[string]any{{"key": "new-checkout", "version": 4, "target_version": 2}, {"key": "tip-presets", "version": 1}},
		}, http.MethodPost, environment + "/flags/promote", `{"source_environment_id": 1,
			"flags": [{"key": "new-checkout", "version": 4, "target_version": 2}, {"key": "tip-presets", "version": 1}]}`},
		{"delete_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7}, http.MethodDelete, flag, ""},
	}
	api := &fakeApi{status: http.StatusOK, response: `{"data":{"id":7}}`}
	session := connect(t, api)

	for _, tt := range tests {
		t.Run(tt.tool, func(t *testing.T) {
			before := len(api.recorded())
			result := callTool(t, session, tt.tool, tt.arguments)
			if result.IsError {
				t.Fatalf("result = %s, want success", resultText(t, result))
			}
			if text := resultText(t, result); text != `{"id":7}` {
				t.Fatalf("text = %s, want the route's data", text)
			}
			requests := api.recorded()[before:]
			if len(requests) != 1 {
				t.Fatalf("requests = %+v, want one", requests)
			}
			got := requests[0]
			if got.method != tt.method || got.target != tt.target {
				t.Fatalf("request = %s %s, want %s %s", got.method, got.target, tt.method, tt.target)
			}
			if !sameJson(t, got.body, tt.body) {
				t.Fatalf("body = %s, want %s", got.body, tt.body)
			}
		})
	}
}

func TestNewHandler_ForwardsTheCaller(t *testing.T) {
	api := &fakeApi{status: http.StatusOK, response: `{"data":{"id":7}}`}
	session := connect(t, api)

	callTool(t, session, "test_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7, "data": map[string]any{}})

	requests := api.recorded()
	if len(requests) != 1 {
		t.Fatalf("requests = %+v, want one", requests)
	}
	header := requests[0].header
	want := map[string]string{
		"Authorization": "Bearer bcn_u_secret",
		"X-Api-Version": "1.0",
		"X-Request-Id":  "req-1",
		"Content-Type":  "application/json",
	}
	for name, value := range want {
		if got := header.Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if !requests[0].inToolCall {
		t.Error("the route request isn't marked as a tool call")
	}
}

func TestNewHandler_AnswersDoneWithoutData(t *testing.T) {
	session := connect(t, &fakeApi{status: http.StatusOK, response: `{}`})

	result := callTool(t, session, "delete_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "flag_id": 7})

	if result.IsError || resultText(t, result) != "Done." {
		t.Fatalf("result = %+v, want Done.", result)
	}
}

func TestNewHandler_ReportsRouteErrorsAsToolErrors(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		response string
		want     string
	}{
		{"error message", http.StatusForbidden, `{"error":{"message":"permission denied: flag:create"}}`, "403 permission denied: flag:create"},
		{"conflict", http.StatusConflict, `{"error":{"message":"flag was changed since you read it"}}`, "409 flag was changed since you read it"},
		{"no body", http.StatusBadGateway, ``, "502 Bad Gateway"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := connect(t, &fakeApi{status: tt.status, response: tt.response})

			result := callTool(t, session, "create_flag", map[string]any{"project_key": "checkout", "environment_id": 2, "key": "a", "name": "A", "type": "BOOLEAN"})

			if !result.IsError {
				t.Fatalf("result = %+v, want a tool error", result)
			}
			if text := resultText(t, result); text != tt.want {
				t.Fatalf("text = %q, want %q", text, tt.want)
			}
		})
	}
}

func TestNewHandler_RefusesBadCallsBeforeTheRoute(t *testing.T) {
	tests := []struct {
		name      string
		tool      string
		arguments map[string]any
	}{
		{"unknown tool", "delete_project", map[string]any{"project_key": "checkout"}},
		{"missing argument", "get_flag", map[string]any{"project_key": "checkout", "environment_id": 2}},
		{"unknown argument", "get_project", map[string]any{"project_key": "checkout", "role": "OWNER"}},
		{"wrong type", "get_flag", map[string]any{"project_key": "checkout", "environment_id": "2", "flag_id": 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeApi{status: http.StatusOK, response: `{"data":{}}`}
			session := connect(t, api)

			result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: tt.tool, Arguments: tt.arguments})

			if err == nil && !result.IsError {
				t.Fatalf("result = %+v, want the call refused", result)
			}
			if requests := api.recorded(); len(requests) != 0 {
				t.Fatalf("requests = %+v, want none", requests)
			}
		})
	}
}

type callerKey struct{}

func TestCall_CancelsTheRouteWithTheCaller(t *testing.T) {
	var cancelled, inToolCall bool
	var callerValue any
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cancelled = r.Context().Err() != nil
		inToolCall = InToolCall(r.Context())
		callerValue = r.Context().Value(callerKey{})
		w.WriteHeader(http.StatusOK)
	})
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), callerKey{}, "outer"))
	cancel()
	if _, _, err := (routes{api: api, versionHeader: "X-API-Version"}).call(ctx, &sdk.CallToolRequest{}, http.MethodGet, "/projects", nil, nil); err != nil {
		t.Fatalf("call: %v", err)
	}
	if !cancelled || !inToolCall || callerValue != nil {
		t.Fatalf("route context cancelled = %t, in tool call = %t, caller value = %v; want cancelled, in a tool call, without the caller's values", cancelled, inToolCall, callerValue)
	}
}
