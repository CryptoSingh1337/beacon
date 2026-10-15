package evaluation_engine

import "testing"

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
