package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	evaluationengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
)

type evaluateResult struct {
	Data *struct {
		Result bool `json:"result"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func postEvaluate(t *testing.T, body string) (int, evaluateResult) {
	t.Helper()
	e := echo.New()
	h := NewEvaluatorHandler(evaluationengine.NewEngine())
	e.POST("/evaluate", h.Evaluate)

	req := httptest.NewRequest(http.MethodPost, "/evaluate", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var res evaluateResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decoding response %q: %v", rec.Body.String(), err)
	}
	return rec.Code, res
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{
			"true",
			`{"rule": "Rider.city == \"Bangalore\" and Rider.age > 20", "data": {"Rider": {"city": "Bangalore", "age": 40}}}`,
			true,
		},
		{
			"false",
			`{"rule": "Rider.age > 50", "data": {"Rider": {"age": 40}}}`,
			false,
		},
		{
			"nested and decimal",
			`{"rule": "Rider.address.city == \"BLR\" and Rider.rating >= 4.5", "data": {"Rider": {"address": {"city": "BLR"}, "rating": 4.5}}}`,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, res := postEvaluate(t, tt.body)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d (error: %+v)", status, http.StatusOK, res.Error)
			}
			if res.Error != nil {
				t.Fatalf("unexpected error: %s", res.Error.Message)
			}
			if res.Data == nil || res.Data.Result != tt.want {
				t.Fatalf("result = %+v, want %v", res.Data, tt.want)
			}
		})
	}
}

func TestEvaluate_Error(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"malformed json", `{"rule": `, http.StatusBadRequest},
		{"missing rule", `{"data": {}}`, http.StatusBadRequest},
		{"syntax error", `{"rule": "Rider.age >", "data": {}}`, http.StatusBadRequest},
		{"unknown identifier", `{"rule": "Rider.age > 1", "data": {"Rider": {}}}`, http.StatusUnprocessableEntity},
		{"missing data", `{"rule": "Rider.age > 1"}`, http.StatusUnprocessableEntity},
		{"type mismatch", `{"rule": "Rider.age > 1", "data": {"Rider": {"age": "forty"}}}`, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, res := postEvaluate(t, tt.body)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if res.Error == nil || res.Error.Message == "" {
				t.Fatal("expected an error message")
			}
			if res.Data != nil {
				t.Fatalf("data = %+v, want null", res.Data)
			}
		})
	}
}
