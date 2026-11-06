package evaluation_engine

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestEvaluationEngine_Evaluate(t *testing.T) {
	data := map[string]any{
		"Rider": map[string]any{
			"age":  40,
			"city": "Bangalore",
		},
	}
	tests := []struct {
		name    string
		rules   []Rule
		want    string
		results []bool
		errs    map[string]error
	}{
		{"first match wins", []Rule{{Id: "a", Expression: `Rider.age > 50`}, {Id: "b", Expression: `Rider.age > 20`}, {Id: "c", Expression: ""}}, "b", []bool{false, true}, nil},
		{"no match", []Rule{{Id: "a", Expression: `Rider.age > 50`}, {Id: "b", Expression: `Rider.city == "Delhi"`}}, "", []bool{false, false}, nil},
		{"catch-all", []Rule{{Id: "a", Expression: `Rider.age > 50`}, {Id: "b", Expression: ""}}, "b", []bool{false, true}, nil},
		{"no rules", nil, "", []bool{}, nil},
		{"syntax error doesn't match", []Rule{{Id: "a", Expression: `Rider.age >`}, {Id: "b", Expression: `Rider.age > 20`}}, "b", []bool{false, true}, map[string]error{"a": ErrSyntax}},
		{"unknown identifier doesn't match", []Rule{{Id: "a", Expression: `Rider.missing > 1`}, {Id: "b", Expression: `Rider.age > 20`}}, "b", []bool{false, true}, map[string]error{"a": ErrUnknownIdentifier}},
		{"type mismatch doesn't match", []Rule{{Id: "a", Expression: `Rider.city > 20`}, {Id: "b", Expression: `Rider.age > 20`}}, "b", []bool{false, true}, map[string]error{"a": ErrTypeMismatch}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewEngine(100).Evaluate(tt.rules, data)
			if got.RuleId != tt.want || got.Matched != (tt.want != "") {
				t.Fatalf("matched = %v, rule = %q, want %q", got.Matched, got.RuleId, tt.want)
			}
			if len(got.Rules) != len(tt.results) {
				t.Fatalf("rules = %+v, want %d results", got.Rules, len(tt.results))
			}
			for i, result := range got.Rules {
				want := tt.errs[result.Id]
				if result.Id != tt.rules[i].Id || result.Matched != tt.results[i] || !errors.Is(result.Err, want) {
					t.Fatalf("rule %d = %+v, want id %q matched %v err %v", i+1, result, tt.rules[i].Id, tt.results[i], want)
				}
			}
		})
	}
}

func TestEvaluationEngine_EvaluateCachesRulesByIdAndVersion(t *testing.T) {
	engine := NewEngine(100)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	steps := []struct {
		name string
		rule Rule
		want bool
	}{
		{"compiled", Rule{Id: "a", Expression: `Rider.age > 50`, Version: 1}, false},
		{"same version is cached", Rule{Id: "a", Expression: `Rider.age > 20`, Version: 1}, false},
		{"new version is compiled", Rule{Id: "a", Expression: `Rider.age > 20`, Version: 2}, true},
		{"no id is compiled", Rule{Expression: `Rider.age > 50`}, false},
		{"no id is never cached", Rule{Expression: `Rider.age > 20`}, true},
	}
	for _, step := range steps {
		if got := engine.Evaluate([]Rule{step.rule}, data).Matched; got != step.want {
			t.Fatalf("%s: matched = %v, want %v", step.name, got, step.want)
		}
	}
}

func TestEvaluationEngine_EvaluateDropsLeastRecentlyUsedRules(t *testing.T) {
	engine := NewEngine(2)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	steps := []struct {
		name string
		rule Rule
		want bool
	}{
		{"a is compiled", Rule{Id: "a", Expression: `Rider.age > 50`, Version: 1}, false},
		{"b is compiled", Rule{Id: "b", Expression: `Rider.age > 50`, Version: 1}, false},
		{"a is cached and now the most recent", Rule{Id: "a", Expression: `Rider.age > 20`, Version: 1}, false},
		{"c is compiled and drops b", Rule{Id: "c", Expression: `Rider.age > 50`, Version: 1}, false},
		{"a is still cached", Rule{Id: "a", Expression: `Rider.age > 20`, Version: 1}, false},
		{"b is compiled again", Rule{Id: "b", Expression: `Rider.age > 20`, Version: 1}, true},
	}
	for _, step := range steps {
		if got := engine.Evaluate([]Rule{step.rule}, data).Matched; got != step.want {
			t.Fatalf("%s: matched = %v, want %v", step.name, got, step.want)
		}
	}
	if engine.recent.Len() != 2 || len(engine.cache) != 2 {
		t.Fatalf("kept %d rules, %d by id, want 2", engine.recent.Len(), len(engine.cache))
	}

	for _, maxCompiledRules := range []int{0, -1} {
		none := NewEngine(maxCompiledRules)
		none.Evaluate([]Rule{{Id: "a", Expression: `Rider.age > 50`, Version: 1}}, data)
		if !none.Evaluate([]Rule{{Id: "a", Expression: `Rider.age > 20`, Version: 1}}, data).Matched || none.recent.Len() != 0 {
			t.Fatalf("NewEngine(%d) kept a compiled rule", maxCompiledRules)
		}
	}
}

func TestEvaluationEngine_EvaluateConcurrently(t *testing.T) {
	engine := NewEngine(3)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for version := range uint64(50) {
				rule := Rule{Id: fmt.Sprintf("rule-%d", version%5), Expression: `Rider.age > 20`, Version: version + uint64(i)}
				if !engine.Evaluate([]Rule{rule}, data).Matched {
					t.Error("rule didn't match")
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestEvaluationEngine_Validate(t *testing.T) {
	engine := NewEngine(100)
	if err := engine.Validate(`Rider.city == "Bangalore" and Rider.age > 20`); err != nil {
		t.Fatalf("valid rule: %v", err)
	}
	if err := engine.Validate(`Rider.age >`); !errors.Is(err, ErrSyntax) {
		t.Fatalf("malformed rule err = %v, want %v", err, ErrSyntax)
	}
	if err := engine.Validate(`Rider.city == "\q"`); !errors.Is(err, ErrSyntax) {
		t.Fatalf("invalid escape err = %v, want %v", err, ErrSyntax)
	}
}

func TestEvaluationEngine_Attributes(t *testing.T) {
	engine := NewEngine(100)
	got, err := engine.Attributes(`Rider.city == "Bangalore" and Rider.tags in all of ["vip"] and Rider.active == false`)
	if err != nil {
		t.Fatalf("valid rule: %v", err)
	}
	want := []Attribute{
		{Path: "Rider.city", Type: AttributeString, Values: []any{"Bangalore"}},
		{Path: "Rider.tags", Type: AttributeStringList, Values: []any{"vip"}},
		{Path: "Rider.active", Type: AttributeBoolean, Values: []any{false}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("attributes = %+v, want %+v", got, want)
	}
	for _, expression := range []string{``, `Rider.age >`} {
		if _, err := engine.Attributes(expression); !errors.Is(err, ErrSyntax) {
			t.Fatalf("Attributes(%q) err = %v, want %v", expression, err, ErrSyntax)
		}
	}
}

func BenchmarkEvaluationEngine_Evaluate(b *testing.B) {
	engine := NewEngine(100)
	data := map[string]any{
		"Rider": map[string]any{
			"age":    40,
			"active": true,
		},
	}
	rules := []Rule{{Id: "a", Expression: `(Rider.age > 20 or Rider.age < 18) and Rider.active == true`}}
	b.ReportAllocs()
	for b.Loop() {
		if !engine.Evaluate(rules, data).Matched {
			b.Fatal("expected rule a to match")
		}
	}
}

func TestEvaluationEngine_Rollout(t *testing.T) {
	engine := NewEngine(100)
	data := map[string]any{"Rider": map[string]any{"id": "r_81ac"}}
	got := engine.Rollout(Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 25}, data)
	if got.Err != nil || got.Bucket != 575 {
		t.Fatalf("rollout = %+v, want bucket %d: the bucket of a seed and value must never change", got, 575)
	}
	if got.Included != (got.Bucket < 2500) {
		t.Fatalf("included = %v for bucket %d at 25%%", got.Included, got.Bucket)
	}
	missing := engine.Rollout(Rollout{Seed: "new-checkout", Attribute: "Rider.missing", Percentage: 100}, data)
	if missing.Included || !errors.Is(missing.Err, ErrUnknownIdentifier) {
		t.Fatalf("missing identifier = %+v, want not included with %v", missing, ErrUnknownIdentifier)
	}
}

func TestEvaluationEngine_RejectsRulesTooDeepToParse(t *testing.T) {
	rule := strings.Repeat("(", 1000) + `Rider.age > 20` + strings.Repeat(")", 1000)
	if err := NewEngine(100).Evaluate([]Rule{{Id: "a", Expression: rule}}, map[string]any{}).Rules[0].Err; !errors.Is(err, ErrSyntax) {
		t.Fatalf("err = %v, want %v", err, ErrSyntax)
	}
}
