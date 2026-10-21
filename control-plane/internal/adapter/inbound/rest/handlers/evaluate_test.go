package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/domain"
)

type stubEvaluator struct {
	result bool
	err    error
	called bool
	rule   string
	data   map[string]any
}

func (s *stubEvaluator) Evaluate(_ context.Context, query domain.EvaluateQuery) (bool, error) {
	s.called, s.rule, s.data = true, query.Rule, query.Data
	return s.result, s.err
}

func postEvaluate(t *testing.T, evaluator *stubEvaluator, body string) (int, result[*EvaluateResponse]) {
	t.Helper()
	e := echo.New()
	e.POST("/evaluate", NewEvaluatorHandler(evaluator).Evaluate)

	req := httptest.NewRequest(http.MethodPost, "/evaluate", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	status, _, res := serve[*EvaluateResponse](t, e, req)
	return status, res
}

func TestEvaluate(t *testing.T) {
	for _, want := range []bool{true, false} {
		t.Run(fmt.Sprint(want), func(t *testing.T) {
			evaluator := &stubEvaluator{result: want}
			status, res := postEvaluate(t, evaluator, `{"rule": "Rider.age > 20", "data": {"Rider": {"age": 40}}}`)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if res.Error != nil {
				t.Fatalf("unexpected error: %s", res.Error.Message)
			}
			if res.Data == nil || res.Data.Result != want {
				t.Fatalf("result = %+v, want %v", res.Data, want)
			}
			if evaluator.rule != "Rider.age > 20" {
				t.Fatalf("rule = %q, want %q", evaluator.rule, "Rider.age > 20")
			}
			wantData := map[string]any{"Rider": map[string]any{"age": float64(40)}}
			if !reflect.DeepEqual(evaluator.data, wantData) {
				t.Fatalf("data = %v, want %v", evaluator.data, wantData)
			}
		})
	}
}

func TestEvaluate_Error(t *testing.T) {
	const validBody = `{"rule": "Rider.age > 1", "data": {}}`
	tests := []struct {
		name       string
		body       string
		err        error
		status     int
		message    string
		wantCalled bool
	}{
		{"malformed json", `{"rule": `, nil, http.StatusBadRequest, "invalid request body", false},
		{"missing rule", `{"data": {}}`, nil, http.StatusBadRequest, "rule is required", false},
		{"invalid rule", validBody, fmt.Errorf("%w: syntax error", domain.ErrInvalidRule), http.StatusBadRequest, "invalid rule: syntax error", true},
		{"invalid data", validBody, fmt.Errorf("%w: type mismatch", domain.ErrInvalidData), http.StatusUnprocessableEntity, "data does not fit rule: type mismatch", true},
		{"unexpected error", validBody, errors.New("boom"), http.StatusInternalServerError, "internal server error", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			evaluator := &stubEvaluator{err: tt.err}
			status, res := postEvaluate(t, evaluator, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if evaluator.called != tt.wantCalled {
				t.Fatalf("evaluator called = %v, want %v", evaluator.called, tt.wantCalled)
			}
			if res.Error == nil || res.Error.Message != tt.message {
				t.Fatalf("error = %+v, want message %q", res.Error, tt.message)
			}
			if res.Data != nil {
				t.Fatalf("data = %+v, want null", res.Data)
			}
		})
	}
}
