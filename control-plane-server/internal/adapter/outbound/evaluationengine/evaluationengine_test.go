package evaluationengine

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
)

func evaluateOne(e *Engine, rule string, data map[string]any) domain.RuleResult {
	return e.Evaluate(context.Background(), domain.EvaluationInput{Rules: []domain.FlagRule{{Expression: &rule}}, Data: data}).Rules[0]
}

func TestEvaluate_OneRule(t *testing.T) {
	tests := []struct {
		name string
		rule string
		data map[string]any
		want bool
	}{
		{"true", `Rider.city == "Bangalore" and Rider.age > 20`, map[string]any{"Rider": map[string]any{"city": "Bangalore", "age": 40}}, true},
		{"false", `Rider.age > 50`, map[string]any{"Rider": map[string]any{"age": 40}}, false},
		{"nested and decimal", `Rider.address.city == "BLR" and Rider.rating >= 4.5`, map[string]any{"Rider": map[string]any{"address": map[string]any{"city": "BLR"}, "rating": 4.5}}, true},
	}
	e := New(evalengine.New(100))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evaluateOne(e, tt.rule, tt.data); got.Err != nil || got.Matched != tt.want {
				t.Fatalf("result = %+v, want matched %v", got, tt.want)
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
		{"unknown segment", `in segment "beta"`, map[string]any{}, domain.ErrInvalidRule},
		{"unknown identifier", `Rider.age > 1`, map[string]any{"Rider": map[string]any{}}, domain.ErrInvalidData},
		{"missing data", `Rider.age > 1`, nil, domain.ErrInvalidData},
		{"type mismatch", `Rider.age > 1`, map[string]any{"Rider": map[string]any{"age": "forty"}}, domain.ErrInvalidData},
	}
	e := New(evalengine.New(100))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evaluateOne(e, tt.rule, tt.data); got.Matched || !errors.Is(got.Err, tt.want) {
				t.Fatalf("result = %+v, want no match with %v", got, tt.want)
			}
		})
	}
}

func TestEvaluate_Rules(t *testing.T) {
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
			got := New(evalengine.New(100)).Evaluate(context.Background(), domain.EvaluationInput{Rules: tt.rules, Data: data})
			if got.RuleId != tt.want || len(got.Rules) != len(tt.results) || got.Rollout != nil {
				t.Fatalf("evaluation = %+v, want rule %q after %d results and no rollout", got, tt.want, len(tt.results))
			}
			for i, result := range got.Rules {
				if result.Id != tt.rules[i].Id || result.Matched != (result.Id == tt.want) || !errors.Is(result.Err, tt.results[i]) {
					t.Fatalf("rule %d = %+v, want id %q and error %v", i+1, result, tt.rules[i].Id, tt.results[i])
				}
			}
		})
	}
}

func TestEvaluate_SameRuleIdInTwoFlags(t *testing.T) {
	e := New(evalengine.New(100))
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	staging := e.Evaluate(context.Background(), domain.EvaluationInput{Rules: []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 50`)}}, Data: data})
	production := e.Evaluate(context.Background(), domain.EvaluationInput{Rules: []domain.FlagRule{{Id: "a", Expression: new(`Rider.age > 20`)}}, Data: data})
	if staging.RuleId != "" || production.RuleId != "a" || production.Rules[0].Id != "a" {
		t.Fatalf("staging = %+v, production = %+v, want each flag's own rule evaluated", staging, production)
	}
}

func TestEvaluate_Segments(t *testing.T) {
	e := New(evalengine.New(100))
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	rules := []domain.FlagRule{{Id: "a", Expression: new(`in segment "adults"`)}, {Id: "b", Expression: new(`in segment "staff"`)}, {Id: "c", Expression: new(`in segment "plan"`)}}
	steps := []struct {
		expression string
		want       string
	}{
		{`Rider.age > 50`, ""},
		{`Rider.age > 20`, "a"},
	}
	for _, step := range steps {
		segments := []domain.Segment{{Id: 3, Key: "adults", Expression: step.expression}, {Id: 4, Key: "plan", Expression: `Rider.plan == "pro"`}}
		got := e.Evaluate(context.Background(), domain.EvaluationInput{Rules: rules, Segments: segments, Data: data})
		if got.RuleId != step.want {
			t.Fatalf("segment %s: rule = %q, want %q", step.expression, got.RuleId, step.want)
		}
		if step.want == "" && (!errors.Is(got.Rules[1].Err, domain.ErrInvalidRule) || !errors.Is(got.Rules[2].Err, domain.ErrInvalidData)) {
			t.Fatalf("rules = %+v, want an unknown segment and a segment that doesn't fit the data", got.Rules)
		}
	}
}

func TestEvaluate_Rollout(t *testing.T) {
	e := New(evalengine.New(100))
	data := map[string]any{"Rider": map[string]any{"id": "r_81ac"}}
	rollout := func(attribute string, percentage float64) *domain.RolloutEvaluation {
		input := domain.EvaluationInput{Rollout: &domain.RolloutInput{Seed: "new-checkout", Attribute: attribute, Percentage: percentage}, Data: data}
		return e.Evaluate(context.Background(), input).Rollout
	}
	if got := rollout("Rider.id", 25); got == nil || got.Err != nil || got.Bucket != 5.75 || !got.Included {
		t.Fatalf("rollout = %+v, want bucket 5.75 in a 25%% rollout", got)
	}
	if got := rollout("Rider.id", 5.75); got == nil || got.Included {
		t.Fatalf("rollout = %+v, want bucket 5.75 outside a 5.75%% rollout", got)
	}
	if missing := rollout("Rider.missing", 100); missing == nil || missing.Included || !errors.Is(missing.Err, domain.ErrInvalidData) {
		t.Fatalf("missing identifier = %+v, want not included with %v", missing, domain.ErrInvalidData)
	}
}

func TestInspect(t *testing.T) {
	e := New(evalengine.New(100))
	got, err := e.Inspect(context.Background(), `Rider.age > 20 and Rider.tags in all of ["vip"] and Rider.active == true or in segment "beta" or not(in segment "staff")`)
	want := domain.RuleInspection{
		Attributes: []domain.RuleAttribute{
			{Path: "Rider.age", Type: domain.AttributeNumber, Values: []any{20.0}},
			{Path: "Rider.tags", Type: domain.AttributeStringList, Values: []any{"vip"}},
			{Path: "Rider.active", Type: domain.AttributeBoolean, Values: []any{true}},
		},
		Segments: []string{"beta", "staff"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Inspect = %+v, %v, want %+v", got, err, want)
	}
	for _, rule := range []string{`Rider.age >`, `in segment "a\"b"`} {
		if _, err := e.Inspect(context.Background(), rule); !errors.Is(err, domain.ErrInvalidRule) {
			t.Fatalf("Inspect(%q) err = %v, want %v", rule, err, domain.ErrInvalidRule)
		}
	}
}
