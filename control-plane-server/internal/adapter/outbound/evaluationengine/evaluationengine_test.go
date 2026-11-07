package evaluationengine

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name string
		rule string
		data map[string]any
		want bool
	}{
		{
			"true",
			`Rider.city == "Bangalore" and Rider.age > 20`,
			map[string]any{"Rider": map[string]any{"city": "Bangalore", "age": 40}},
			true,
		},
		{
			"false",
			`Rider.age > 50`,
			map[string]any{"Rider": map[string]any{"age": 40}},
			false,
		},
		{
			"nested and decimal",
			`Rider.address.city == "BLR" and Rider.rating >= 4.5`,
			map[string]any{"Rider": map[string]any{"address": map[string]any{"city": "BLR"}, "rating": 4.5}},
			true,
		},
	}
	e := New(evalengine.NewEngine(100))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.Evaluate(context.Background(), tt.rule, tt.data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("result = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluate_Error(t *testing.T) {
	tests := []struct {
		name string
		rule string
		data map[string]any
		want error
	}{
		{"syntax error", `Rider.age >`, map[string]any{}, domain.ErrInvalidRule},
		{"unknown identifier", `Rider.age > 1`, map[string]any{"Rider": map[string]any{}}, domain.ErrInvalidData},
		{"missing data", `Rider.age > 1`, nil, domain.ErrInvalidData},
		{"type mismatch", `Rider.age > 1`, map[string]any{"Rider": map[string]any{"age": "forty"}}, domain.ErrInvalidData},
	}
	e := New(evalengine.NewEngine(100))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.Evaluate(context.Background(), tt.rule, tt.data)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if got {
				t.Fatal("result = true, want false")
			}
		})
	}
}

func TestValidate(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	if err := e.Validate(context.Background(), `Rider.city == "Bangalore" and Rider.age > 20`); err != nil {
		t.Fatalf("valid rule: %v", err)
	}
	if err := e.Validate(context.Background(), `Rider.age >`); !errors.Is(err, domain.ErrInvalidRule) {
		t.Fatalf("malformed rule err = %v, want %v", err, domain.ErrInvalidRule)
	}
}

func TestEvaluateRules(t *testing.T) {
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	tests := []struct {
		name    string
		rules   []domain.FlagRule
		want    string
		results []error
	}{
		{"first match wins", []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 50`)}, {Id: "b", Expression: new(`Rider.age > 20`)}, {Id: "c"}}, "b", []error{nil, nil}},
		{"catch-all", []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 50`)}, {Id: "b"}}, "b", []error{nil, nil}},
		{"no match", []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 50`)}}, "", []error{nil}},
		{"failing rules don't match", []domain.FlagRule{{Id: "a", Expression: new(`Rider.plan == "pro"`)}, {Id: "b", Expression: new(`Rider.age >`)}, {Id: "c"}}, "c", []error{domain.ErrInvalidData, domain.ErrInvalidRule, nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := New(evalengine.NewEngine(100)).EvaluateRules(context.Background(), 7, tt.rules, 1, nil, data)
			if got.RuleId != tt.want || len(got.Rules) != len(tt.results) {
				t.Fatalf("evaluation = %+v, want rule %q after %d results", got, tt.want, len(tt.results))
			}
			for i, result := range got.Rules {
				if result.Id != tt.rules[i].Id || result.Matched != (result.Id == tt.want) || !errors.Is(result.Err, tt.results[i]) {
					t.Fatalf("rule %d = %+v, want id %q and error %v", i+1, result, tt.rules[i].Id, tt.results[i])
				}
			}
		})
	}
}

func TestEvaluateRules_CachesByVersion(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	steps := []struct {
		expression string
		version    uint64
		want       string
	}{
		{`Rider.age > 50`, 1, ""},
		{`Rider.age > 20`, 1, ""},
		{`Rider.age > 20`, 2, "a"},
	}
	for _, step := range steps {
		got := e.EvaluateRules(context.Background(), 7, []domain.FlagRule{{Id: "a", Expression: new(step.expression)}}, step.version, nil, data)
		if got.RuleId != step.want {
			t.Fatalf("version %d, %s: rule = %q, want %q", step.version, step.expression, got.RuleId, step.want)
		}
	}
}

func TestEvaluateRules_SharedRuleIdsPerFlag(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	staging := e.EvaluateRules(context.Background(), 7, []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 50`)}}, 3, nil, data)
	production := e.EvaluateRules(context.Background(), 12, []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 20`)}}, 3, nil, data)
	if staging.RuleId != "" || production.RuleId != "a" || production.Rules[0].Id != "a" {
		t.Fatalf("staging = %+v, production = %+v, want each flag's own rule evaluated", staging, production)
	}
}

func TestEvaluateRules_Segments(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	rules := []domain.FlagRule{{Id: "a", Expression: new(`in segment "adults"`)}, {Id: "b", Expression: new(`in segment "staff"`)}, {Id: "c", Expression: new(`in segment "plan"`)}}
	steps := []struct {
		segment domain.Segment
		want    string
	}{
		{domain.Segment{Id: 3, Key: "adults", Expression: `Rider.age > 50`, Version: 1}, ""},
		{domain.Segment{Id: 3, Key: "adults", Expression: `Rider.age > 20`, Version: 2}, "a"},
	}
	for _, step := range steps {
		segments := []domain.Segment{step.segment, {Id: 4, Key: "plan", Expression: `Rider.plan == "pro"`, Version: 1}}
		got := e.EvaluateRules(context.Background(), 7, rules, 1, segments, data)
		if got.RuleId != step.want {
			t.Fatalf("segment version %d: rule = %q, want %q", step.segment.Version, got.RuleId, step.want)
		}
		if step.want == "" && (!errors.Is(got.Rules[1].Err, domain.ErrInvalidRule) || !errors.Is(got.Rules[2].Err, domain.ErrInvalidData)) {
			t.Fatalf("rules = %+v, want an unknown segment and a segment that doesn't fit the data", got.Rules)
		}
	}
}

func TestSegments(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	got, err := e.Segments(context.Background(), `in segment "beta" or not(in segment "staff")`)
	if err != nil || !reflect.DeepEqual(got, []string{"beta", "staff"}) {
		t.Fatalf("segments = %q, %v, want [beta staff]", got, err)
	}
	if _, err := e.Segments(context.Background(), `in segment "a\"b"`); !errors.Is(err, domain.ErrInvalidRule) {
		t.Fatalf("err = %v, want %v", err, domain.ErrInvalidRule)
	}
}

func TestAttributes(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	got, err := e.Attributes(context.Background(), `Rider.age > 20 and Rider.tags in all of ["vip"] and Rider.active == true`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []domain.RuleAttribute{
		{Path: "Rider.age", Type: domain.AttributeNumber, Values: []any{20.0}},
		{Path: "Rider.tags", Type: domain.AttributeStringList, Values: []any{"vip"}},
		{Path: "Rider.active", Type: domain.AttributeBoolean, Values: []any{true}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("attributes = %+v, want %+v", got, want)
	}
	if _, err := e.Attributes(context.Background(), `Rider.age >`); !errors.Is(err, domain.ErrInvalidRule) {
		t.Fatalf("err = %v, want %v", err, domain.ErrInvalidRule)
	}
}

func TestRollout(t *testing.T) {
	e := New(evalengine.NewEngine(100))
	data := map[string]any{"Rider": map[string]any{"id": "r_81ac"}}
	got := e.Rollout(context.Background(), "new-checkout", "Rider.id", 25, data)
	if got.Err != nil || got.Bucket != 5.75 || !got.Included {
		t.Fatalf("rollout = %+v, want bucket 5.75 in a 25%% rollout", got)
	}
	if got := e.Rollout(context.Background(), "new-checkout", "Rider.id", 5.75, data); got.Included {
		t.Fatalf("rollout = %+v, want bucket 5.75 outside a 5.75%% rollout", got)
	}
	missing := e.Rollout(context.Background(), "new-checkout", "Rider.missing", 100, data)
	if missing.Included || !errors.Is(missing.Err, domain.ErrInvalidData) {
		t.Fatalf("missing identifier = %+v, want not included with %v", missing, domain.ErrInvalidData)
	}
}
