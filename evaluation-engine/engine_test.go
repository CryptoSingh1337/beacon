package evaluation_engine

import (
	"errors"
	"strings"
	"testing"
)

func TestEvaluationEngine_Evaluate(t *testing.T) {

	engine := NewEngine()
	data := map[string]any{
		"Rider": map[string]any{
			"age":    10,
			"active": "true",
		},
	}
	_, err := engine.Evaluate("(Rider.age > 20 or Rider.age < 18) and Rider.active == \"true\"", data)
	if err != nil {
		t.Error(err)
	}
}

func TestEvaluationEngine_Validate(t *testing.T) {
	engine := NewEngine()
	if err := engine.Validate(`Rider.city == "Bangalore" and Rider.age > 20`); err != nil {
		t.Fatalf("valid rule: %v", err)
	}
	if err := engine.Validate(`Rider.age >`); !errors.Is(err, ErrSyntax) {
		t.Fatalf("malformed rule err = %v, want %v", err, ErrSyntax)
	}
}

func BenchmarkEvaluationEngine_Evaluate(b *testing.B) {
	engine := NewEngine()
	data := map[string]any{
		"Rider": map[string]any{
			"age":    40,
			"active": "true",
		},
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := engine.Evaluate(`(Rider.age > 20 or Rider.age < 18) and Rider.active == "true"`, data); err != nil {
			b.Fatal(err)
		}
	}
}

func TestEvaluationEngine_RejectsRulesTooDeepToParse(t *testing.T) {
	rule := strings.Repeat("(", 4_000_000) + `Rider.age > 20` + strings.Repeat(")", 4_000_000)
	if _, err := NewEngine().Evaluate(rule, map[string]any{}); !errors.Is(err, ErrSyntax) {
		t.Fatalf("err = %v, want %v", err, ErrSyntax)
	}
}
