package distribution

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type recordedRequest struct {
	path   string
	apiKey string
	body   string
}

func fakeCentrifugo(t *testing.T, result string) (*Service, *[]recordedRequest) {
	t.Helper()
	var requests []recordedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}
		requests = append(requests, recordedRequest{path: r.URL.Path, apiKey: r.Header.Get("X-API-Key"), body: string(body)})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"result":`+result+`}`)
	}))
	t.Cleanup(server.Close)
	service, err := New(Config{ApiUrl: server.URL + "/api", ApiKey: "api-key", TokenSecret: "a-token-secret-of-at-least-32-bytes", TokenTTL: 10 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	return service, &requests
}

func claims(t *testing.T, jwt string) map[string]any {
	t.Helper()
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts, want 3", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(payload, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestChannel(t *testing.T) {
	if got := Channel(42); got != "flags:42" {
		t.Fatalf("Channel(42) = %q, want flags:42", got)
	}
}

func TestIssueTokens(t *testing.T) {
	service, _ := fakeCentrifugo(t, `{}`)
	before := time.Now()

	tokens, err := service.IssueTokens("api_key:7", 2)
	if err != nil {
		t.Fatal(err)
	}

	if tokens.Channel != "flags:2" {
		t.Errorf("channel = %q, want flags:2", tokens.Channel)
	}
	if tokens.ExpiresAt.Before(before.Add(9*time.Minute)) || tokens.ExpiresAt.After(before.Add(11*time.Minute)) {
		t.Errorf("expires at %v, want about 10 minutes from now", tokens.ExpiresAt)
	}
	connection := claims(t, tokens.Connection)
	subscription := claims(t, tokens.Subscription)
	for name, c := range map[string]map[string]any{"connection": connection, "subscription": subscription} {
		if c["sub"] != "api_key:7" {
			t.Errorf("%s sub = %v, want api_key:7", name, c["sub"])
		}
		if c["exp"] != float64(tokens.ExpiresAt.Unix()) {
			t.Errorf("%s exp = %v, want %d", name, c["exp"], tokens.ExpiresAt.Unix())
		}
	}
	if _, ok := connection["channel"]; ok {
		t.Errorf("connection token has a channel claim")
	}
	if subscription["channel"] != "flags:2" {
		t.Errorf("subscription channel = %v, want flags:2", subscription["channel"])
	}
}

func TestStreamPosition(t *testing.T) {
	service, requests := fakeCentrifugo(t, `{"offset":5,"epoch":"abc"}`)

	position, err := service.StreamPosition(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}

	if position != (Position{Offset: 5, Epoch: "abc"}) {
		t.Errorf("position = %+v, want offset 5 epoch abc", position)
	}
	if len(*requests) != 1 {
		t.Fatalf("got %d requests, want 1", len(*requests))
	}
	request := (*requests)[0]
	if request.path != "/api/history" || request.apiKey != "api-key" {
		t.Errorf("request to %s with key %q, want /api/history with api-key", request.path, request.apiKey)
	}
	assertJSON(t, request.body, `{"channel":"flags:2"}`)
}

func TestPublishFlag(t *testing.T) {
	service, requests := fakeCentrifugo(t, `{"offset":1,"epoch":"abc"}`)
	expression := "user.age > 30"
	percentage := 25.0
	startsAt := time.Date(2026, 11, 17, 9, 0, 0, 0, time.UTC)

	err := service.PublishFlag(context.Background(), 2, Flag{
		Key:      "new-checkout",
		Type:     "BOOLEAN",
		Enabled:  true,
		Rules:    []Rule{{Id: "r1", Expression: &expression, Value: json.RawMessage(`true`)}, {Id: "r2", Value: json.RawMessage(`false`)}},
		Rollout:  &Rollout{Type: "PERCENTAGE", Config: RolloutConfig{Schema: "v1", Attribute: "user.id", Percentage: &percentage}},
		StartsAt: startsAt,
		Version:  3,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(*requests) != 1 || (*requests)[0].path != "/api/publish" {
		t.Fatalf("requests = %+v, want one to /api/publish", *requests)
	}
	assertJSON(t, (*requests)[0].body, `{"channel":"flags:2","data":{"type":"flag.upserted","flag":{
		"key":"new-checkout","type":"BOOLEAN","enabled":true,
		"rules":[{"id":"r1","expression":"user.age > 30","value":true},{"id":"r2","expression":null,"value":false}],
		"rollout":{"type":"PERCENTAGE","config":{"schema":"v1","attribute":"user.id","percentage":25}},
		"starts_at":"2026-11-17T09:00:00Z","ends_at":null,"version":3,"updated_at":null}}}`)
}

func TestPublishFlagWithoutRules(t *testing.T) {
	service, requests := fakeCentrifugo(t, `{}`)

	if err := service.PublishFlag(context.Background(), 2, Flag{Key: "empty", Type: "BOOLEAN"}); err != nil {
		t.Fatal(err)
	}

	var body struct {
		Data FlagEvent `json:"data"`
	}
	if err := json.Unmarshal([]byte((*requests)[0].body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.Flag.Rules == nil || len(body.Data.Flag.Rules) != 0 {
		t.Errorf("rules = %v, want an empty list", body.Data.Flag.Rules)
	}
}

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("got invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want invalid JSON: %v", err)
	}
	gotJSON, _ := json.Marshal(gotValue)
	wantJSON, _ := json.Marshal(wantValue)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("JSON = %s, want %s", gotJSON, wantJSON)
	}
}
