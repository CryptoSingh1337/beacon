package resendsender

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/resend/resend-go/v4"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/adapter/outbound/mailer"
)

type reply struct {
	status     int
	retryAfter string
}

type call struct {
	method         string
	path           string
	authorization  string
	idempotencyKey string
	body           map[string]any
}

type fakeResend struct {
	mu      sync.Mutex
	replies []reply
	calls   []call
}

func (f *fakeResend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]any
	json.NewDecoder(r.Body).Decode(&body)
	f.calls = append(f.calls, call{
		method:         r.Method,
		path:           r.URL.Path,
		authorization:  r.Header.Get("Authorization"),
		idempotencyKey: r.Header.Get("Idempotency-Key"),
		body:           body,
	})
	next := reply{status: http.StatusOK}
	if len(f.calls) <= len(f.replies) {
		next = f.replies[len(f.calls)-1]
	}
	w.Header().Set("Content-Type", "application/json")
	if next.retryAfter != "" {
		w.Header().Set("retry-after", next.retryAfter)
	}
	w.WriteHeader(next.status)
	if next.status == http.StatusOK {
		w.Write([]byte(`{"id": "4ef9a417-02e9-4d39-ad75-9611e0fcc33c"}`))
		return
	}
	w.Write([]byte(`{"statusCode": ` + strconv.Itoa(next.status) + `, "name": "error", "message": "failed"}`))
}

func (f *fakeResend) recorded() []call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]call(nil), f.calls...)
}

func newSender(t *testing.T, replies ...reply) (*Sender, *fakeResend) {
	t.Helper()
	fake := &fakeResend{replies: replies}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	s := New("re_test_key")
	base, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatalf("parsing server URL: %v", err)
	}
	s.client.BaseURL = base
	s.backoff = time.Millisecond
	return s, fake
}

func testMessage() mailer.Message {
	return mailer.Message{
		From:    &mail.Address{Name: "Beacon", Address: "no-reply@beacon.dev"},
		To:      &mail.Address{Name: "Alice", Address: "alice@example.com"},
		Subject: "Reset your Beacon password",
		Html:    "<p>Hi Alice,</p>",
	}
}

func TestSend(t *testing.T) {
	s, fake := newSender(t)

	if err := s.Send(context.Background(), testMessage()); err != nil {
		t.Fatalf("Send: %v", err)
	}

	calls := fake.recorded()
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	got := calls[0]
	if got.method != http.MethodPost || got.path != "/emails" {
		t.Fatalf("request = %s %s, want POST /emails", got.method, got.path)
	}
	if got.authorization != "Bearer re_test_key" {
		t.Fatalf("Authorization = %q, want the API key as a bearer token", got.authorization)
	}
	if got.idempotencyKey == "" {
		t.Fatal("Idempotency-Key is empty")
	}
	want := map[string]any{
		"from":    `"Beacon" <no-reply@beacon.dev>`,
		"to":      []any{"alice@example.com"},
		"subject": "Reset your Beacon password",
		"html":    "<p>Hi Alice,</p>",
	}
	for field, value := range want {
		gotJson, _ := json.Marshal(got.body[field])
		wantJson, _ := json.Marshal(value)
		if string(gotJson) != string(wantJson) {
			t.Fatalf("%s = %s, want %s", field, gotJson, wantJson)
		}
	}
}

func TestSend_EachSendHasItsOwnIdempotencyKey(t *testing.T) {
	s, fake := newSender(t)

	for range 2 {
		if err := s.Send(context.Background(), testMessage()); err != nil {
			t.Fatalf("Send: %v", err)
		}
	}

	calls := fake.recorded()
	if calls[0].idempotencyKey == calls[1].idempotencyKey {
		t.Fatalf("two sends shared the idempotency key %q", calls[0].idempotencyKey)
	}
}

func TestSend_Retries(t *testing.T) {
	tests := []struct {
		name      string
		replies   []reply
		wantCalls int
		wantErr   bool
	}{
		{"rate limited then sent", []reply{{status: http.StatusTooManyRequests, retryAfter: "0"}}, 2, false},
		{"rate limited without retry-after", []reply{{status: http.StatusTooManyRequests}}, 2, false},
		{"server error then sent", []reply{{status: http.StatusInternalServerError}}, 2, false},
		{"unavailable twice then sent", []reply{{status: http.StatusServiceUnavailable}, {status: http.StatusBadGateway}}, 3, false},
		{"server error every time", []reply{{status: http.StatusInternalServerError}, {status: http.StatusInternalServerError}, {status: http.StatusInternalServerError}}, 3, true},
		{"unverified domain", []reply{{status: http.StatusForbidden}}, 1, true},
		{"invalid parameter", []reply{{status: http.StatusUnprocessableEntity}}, 1, true},
		{"invalid key", []reply{{status: http.StatusUnauthorized}}, 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, fake := newSender(t, tt.replies...)

			err := s.Send(context.Background(), testMessage())

			if tt.wantErr != (err != nil) {
				t.Fatalf("Send error = %v, want an error %v", err, tt.wantErr)
			}
			calls := fake.recorded()
			if len(calls) != tt.wantCalls {
				t.Fatalf("calls = %d, want %d", len(calls), tt.wantCalls)
			}
			for _, c := range calls[1:] {
				if c.idempotencyKey != calls[0].idempotencyKey {
					t.Fatalf("retry sent idempotency key %q, want %q", c.idempotencyKey, calls[0].idempotencyKey)
				}
			}
		})
	}
}

func TestSend_GivesUpWhenTheWaitPassesTheDeadline(t *testing.T) {
	s, fake := newSender(t, reply{status: http.StatusTooManyRequests, retryAfter: "60"})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	err := s.Send(ctx, testMessage())
	elapsed := time.Since(start)

	if !errors.Is(err, resend.ErrRateLimit) {
		t.Fatalf("Send error = %v, want the rate limit error", err)
	}
	if len(fake.recorded()) != 1 {
		t.Fatalf("calls = %d, want 1", len(fake.recorded()))
	}
	if elapsed > time.Second {
		t.Fatalf("Send took %v, want it to give up at once", elapsed)
	}
}
