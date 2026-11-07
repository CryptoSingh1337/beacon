package evalengine

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestEngine_Evaluate(t *testing.T) {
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
			got := New(100).Evaluate(Input{Rules: tt.rules, Data: data})
			if got.RuleId != tt.want || got.Matched != (tt.want != "") || got.Rollout != nil {
				t.Fatalf("matched = %v, rule = %q, rollout = %+v, want %q and no rollout", got.Matched, got.RuleId, got.Rollout, tt.want)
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

func TestEngine_EvaluateCachesByExpression(t *testing.T) {
	engine := New(100)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	steps := []struct {
		name string
		rule Rule
		want bool
	}{
		{"compiled", Rule{Id: "a", Expression: `Rider.age > 50`}, false},
		{"same text under another id is cached", Rule{Id: "b", Expression: `Rider.age > 50`}, false},
		{"new text under the same id is compiled", Rule{Id: "a", Expression: `Rider.age > 20`}, true},
		{"no id is cached", Rule{Expression: `Rider.age > 20`}, true},
		{"empty text isn't cached", Rule{Id: "c"}, true},
		{"failed compile isn't cached", Rule{Id: "d", Expression: `Rider.age >`}, false},
	}
	for _, step := range steps {
		if got := engine.Evaluate(Input{Rules: []Rule{step.rule}, Data: data}).Matched; got != step.want {
			t.Fatalf("%s: matched = %v, want %v", step.name, got, step.want)
		}
	}
	if engine.compiled.recent.Len() != 2 || len(engine.compiled.byText) != 2 {
		t.Fatalf("kept %d expressions, %d by text, want 2", engine.compiled.recent.Len(), len(engine.compiled.byText))
	}

	shared := New(100)
	evaluation := shared.Evaluate(Input{
		Rules:    []Rule{{Id: "a", Expression: `in segment "adults"`}, {Id: "b", Expression: `Rider.age > 18`}},
		Segments: []Segment{{Key: "adults", Expression: `Rider.age > 18`}},
		Data:     data,
	})
	if _, err := shared.Inspect(`Rider.age > 18`); err != nil || !evaluation.Matched {
		t.Fatalf("evaluation = %+v, inspect err = %v, want a match and a valid expression", evaluation, err)
	}
	if shared.compiled.recent.Len() != 2 {
		t.Fatalf("kept %d expressions, want 2: rules, segments and Inspect share one cache", shared.compiled.recent.Len())
	}
}

func TestEngine_EvaluateDropsLeastRecentlyUsed(t *testing.T) {
	engine := New(2)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	a, b, c := `Rider.age > 10`, `Rider.age > 20`, `Rider.age > 30`
	for _, text := range []string{a, b, a, c} {
		engine.Evaluate(Input{Rules: []Rule{{Expression: text}}, Data: data})
	}
	_, keptA := engine.compiled.byText[a]
	_, keptB := engine.compiled.byText[b]
	if !keptA || keptB || engine.compiled.recent.Len() != 2 || len(engine.compiled.byText) != 2 {
		t.Fatalf("kept %v, want a and c: b is the least recently used", engine.compiled.byText)
	}

	for _, maxCompiled := range []int{0, -1} {
		none := New(maxCompiled)
		if !none.Evaluate(Input{Rules: []Rule{{Expression: a}}, Data: data}).Matched || none.compiled.recent.Len() != 0 {
			t.Fatalf("New(%d) kept a compiled expression", maxCompiled)
		}
	}
}

func TestEngine_EvaluateConcurrently(t *testing.T) {
	engine := New(3)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for n := range 50 {
				rule := Rule{Id: "rule", Expression: fmt.Sprintf("Rider.age > %d", (n+i)%30)}
				if !engine.Evaluate(Input{Rules: []Rule{rule}, Data: data}).Matched {
					t.Error("rule didn't match")
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestEngine_EvaluateSegments(t *testing.T) {
	data := map[string]any{"Rider": map[string]any{"age": 40, "city": "Pune"}}
	segments := []Segment{
		{Key: "pune", Expression: `Rider.city == "Pune"`},
		{Key: "seniors", Expression: `Rider.age > 60`},
		{Key: "pune", Expression: `Rider.city == "Delhi"`},
		{Key: "plan", Expression: `Rider.plan == "pro"`},
		{Key: "broken", Expression: `Rider.age >`},
		{Key: "nested", Expression: `Rider.age > 20 or in segment "pune"`},
	}
	tests := []struct {
		name    string
		rules   []Rule
		want    string
		results []bool
		errs    map[string]error
	}{
		{"segment matches", []Rule{{Id: "a", Expression: `in segment "seniors"`}, {Id: "b", Expression: `in segment "pune" and Rider.age > 20`}}, "b", []bool{false, true}, nil},
		{"first segment with a key wins", []Rule{{Id: "a", Expression: `in segment "pune"`}}, "a", []bool{true}, nil},
		{"unknown segment doesn't match", []Rule{{Id: "a", Expression: `in segment "vip"`}, {Id: "b", Expression: ""}}, "b", []bool{false, true}, map[string]error{"a": ErrUnknownSegment}},
		{"segment error doesn't match", []Rule{{Id: "a", Expression: `in segment "plan"`}, {Id: "b", Expression: `not(in segment "seniors")`}}, "b", []bool{false, true}, map[string]error{"a": ErrUnknownIdentifier}},
		{"segment used twice", []Rule{{Id: "a", Expression: `in segment "seniors" or not(in segment "seniors") and in segment "pune"`}}, "a", []bool{true}, nil},
		{"unknown segment fails whatever the data", []Rule{{Id: "a", Expression: `Rider.age > 20 or in segment "vip"`}}, "", []bool{false}, map[string]error{"a": ErrUnknownSegment}},
		{"broken segment fails whatever the data", []Rule{{Id: "a", Expression: `Rider.age > 20 or in segment "broken"`}}, "", []bool{false}, map[string]error{"a": ErrSyntax}},
		{"nested segment fails whatever the data", []Rule{{Id: "a", Expression: `Rider.age > 20 or in segment "nested"`}}, "", []bool{false}, map[string]error{"a": ErrUnknownSegment}},
		{"segment data error is skipped by or", []Rule{{Id: "a", Expression: `Rider.age > 20 or in segment "plan"`}}, "a", []bool{true}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := New(100).Evaluate(Input{Rules: tt.rules, Segments: segments, Data: data})
			if got.RuleId != tt.want || got.Matched != (tt.want != "") {
				t.Fatalf("matched = %v, rule = %q, want %q", got.Matched, got.RuleId, tt.want)
			}
			if len(got.Rules) != len(tt.results) {
				t.Fatalf("rules = %+v, want %d results", got.Rules, len(tt.results))
			}
			for i, result := range got.Rules {
				want := tt.errs[result.Id]
				if result.Matched != tt.results[i] || !errors.Is(result.Err, want) {
					t.Fatalf("rule %d = %+v, want matched %v err %v", i+1, result, tt.results[i], want)
				}
			}
		})
	}

	broken := New(100).Evaluate(Input{Rules: []Rule{{Id: "a", Expression: `in segment "bad"`}}, Segments: []Segment{{Key: "bad", Expression: `Rider.age >`}}, Data: data})
	if err := broken.Rules[0].Err; !errors.Is(err, ErrSyntax) || !strings.HasPrefix(err.Error(), `segment "bad": `) {
		t.Fatalf("segment syntax error = %v, want %v naming the segment", err, ErrSyntax)
	}
}

func TestEngine_EvaluateSegmentChangeKeepsRulesCached(t *testing.T) {
	engine := New(100)
	data := map[string]any{"Rider": map[string]any{"age": 40}}
	rules := []Rule{{Id: "rule", Expression: `in segment "adults"`}}
	steps := []struct {
		expression string
		want       bool
	}{
		{`Rider.age > 50`, false},
		{`Rider.age > 20`, true},
	}
	for _, step := range steps {
		if got := engine.Evaluate(Input{Rules: rules, Segments: []Segment{{Key: "adults", Expression: step.expression}}, Data: data}).Matched; got != step.want {
			t.Fatalf("segment %s: matched = %v, want %v", step.expression, got, step.want)
		}
	}
	if engine.compiled.recent.Len() != 3 {
		t.Fatalf("kept %d expressions, want the rule and both segment texts", engine.compiled.recent.Len())
	}
}

func TestEngine_EvaluateRollout(t *testing.T) {
	engine := New(100)
	data := map[string]any{"Rider": map[string]any{"id": "r_81ac", "age": 40}}
	got := engine.Evaluate(Input{
		Rules:   []Rule{{Id: "a", Expression: `Rider.age > 50`}},
		Rollout: &Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 25},
		Data:    data,
	})
	if got.Matched || got.Rollout == nil || got.Rollout.Err != nil || got.Rollout.Bucket != 575 {
		t.Fatalf("evaluation = %+v, rollout = %+v, want no match and bucket %d: the bucket of a seed and value must never change", got, got.Rollout, 575)
	}
	if got.Rollout.Included != (got.Rollout.Bucket < 2500) {
		t.Fatalf("included = %v for bucket %d at 25%%", got.Rollout.Included, got.Rollout.Bucket)
	}
	missing := engine.Evaluate(Input{Rollout: &Rollout{Seed: "new-checkout", Attribute: "Rider.missing", Percentage: 100}, Data: data}).Rollout
	if missing == nil || missing.Included || !errors.Is(missing.Err, ErrUnknownIdentifier) {
		t.Fatalf("missing identifier = %+v, want not included with %v", missing, ErrUnknownIdentifier)
	}
}

func TestEngine_Inspect(t *testing.T) {
	engine := New(100)
	got, err := engine.Inspect(`in segment "beta" and Rider.city == "Bangalore" and Rider.tags in all of ["vip"] or not(in segment "staff")`)
	want := Inspection{
		Attributes: []Attribute{
			{Path: "Rider.city", Type: AttributeString, Values: []any{"Bangalore"}},
			{Path: "Rider.tags", Type: AttributeStringList, Values: []any{"vip"}},
		},
		Segments: []string{"beta", "staff"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Inspect = %+v, %v, want %+v", got, err, want)
	}

	got.Segments[0], got.Attributes[0].Values[0] = "changed", "changed"
	if again, _ := engine.Inspect(`in segment "beta" and Rider.city == "Bangalore" and Rider.tags in all of ["vip"] or not(in segment "staff")`); !reflect.DeepEqual(again, want) {
		t.Fatalf("Inspect after changing a result = %+v, want %+v: results must not share the cached expression", again, want)
	}

	for _, expression := range []string{``, `Rider.age >`, `Rider.city == "\q"`, `in segment "a\"b"`, `in other "x"`} {
		if _, err := engine.Inspect(expression); !errors.Is(err, ErrSyntax) {
			t.Fatalf("Inspect(%q) err = %v, want %v", expression, err, ErrSyntax)
		}
	}
}

func TestEngine_RejectsRulesTooDeepToParse(t *testing.T) {
	rule := strings.Repeat("(", 1000) + `Rider.age > 20` + strings.Repeat(")", 1000)
	if err := New(100).Evaluate(Input{Rules: []Rule{{Id: "a", Expression: rule}}, Data: map[string]any{}}).Rules[0].Err; !errors.Is(err, ErrSyntax) {
		t.Fatalf("err = %v, want %v", err, ErrSyntax)
	}
}

func BenchmarkEngine_Evaluate(b *testing.B) {
	engine := New(100)
	input := Input{
		Rules: []Rule{{Id: "a", Expression: `(Rider.age > 20 or Rider.age < 18) and Rider.active == true`}},
		Data: map[string]any{
			"Rider": map[string]any{
				"age":    40,
				"active": true,
			},
		},
	}
	b.ReportAllocs()
	for b.Loop() {
		if !engine.Evaluate(input).Matched {
			b.Fatal("expected rule a to match")
		}
	}
}
