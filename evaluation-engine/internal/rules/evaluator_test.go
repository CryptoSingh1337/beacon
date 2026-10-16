package rules

import (
	"reflect"
	"testing"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

func comparisonOf(t *testing.T, expression string) ruleparser.IComparisonContext {
	t.Helper()
	rule, err := Compile(expression)
	if err != nil {
		t.Fatalf("Compile(%q): unexpected error: %v", expression, err)
	}
	or := rule.tree.Or_expr().(*ruleparser.OrExpressionContext)
	and := or.And_expr(0).(*ruleparser.AndExpressionContext)
	return and.Unary_expr(0).(*ruleparser.ComparisonExpressionContext).Comparison()
}

func TestEvaluator_NonBooleanOperand(t *testing.T) {
	tests := []struct {
		name  string
		visit func(e *evaluator) any
	}{
		{"or", func(e *evaluator) any {
			ctx := ruleparser.NewOrExpressionContext(nil, ruleparser.NewEmptyOr_exprContext())
			ctx.AddChild(ruleparser.NewEmptyAnd_exprContext())
			return e.VisitOrExpression(ctx)
		}},
		{"and", func(e *evaluator) any {
			ctx := ruleparser.NewAndExpressionContext(nil, ruleparser.NewEmptyAnd_exprContext())
			ctx.AddChild(ruleparser.NewEmptyUnary_exprContext())
			return e.VisitAndExpression(ctx)
		}},
		{"not", func(e *evaluator) any {
			ctx := ruleparser.NewNotExpressionContext(nil, ruleparser.NewEmptyUnary_exprContext())
			ctx.AddChild(ruleparser.NewEmptyOr_exprContext())
			return e.VisitNotExpression(ctx)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.visit(newEvaluator(nil)); got != false {
				t.Fatalf("got %v, want false", got)
			}
		})
	}
}

func TestEvaluator_UnsupportedNumericOperator(t *testing.T) {
	parsed := comparisonOf(t, `Rider.age > 1`).(*ruleparser.NumberComparisonContext)

	ctx := ruleparser.NewNumberComparisonContext(nil, ruleparser.NewEmptyComparisonContext())
	ctx.AddTokenNode(parsed.VARIABLE().GetSymbol())
	ctx.AddTokenNode(parsed.NUMBER().GetSymbol())

	e := newEvaluator(riderData())
	if got := e.VisitNumberComparison(ctx); got != false {
		t.Fatalf("got %v, want false", got)
	}
	if e.err == nil {
		t.Fatal("expected an error for a comparison without an operator")
	}
}

func TestEvaluator_UnsupportedArray(t *testing.T) {
	parsed := comparisonOf(t, `Rider.age in one of [40]`).(*ruleparser.InOneOfComparisonContext)

	ctx := ruleparser.NewInOneOfComparisonContext(nil, ruleparser.NewEmptyComparisonContext())
	ctx.AddTokenNode(parsed.VARIABLE().GetSymbol())
	ctx.AddChild(ruleparser.NewEmptyArray_valueContext())

	e := newEvaluator(riderData())
	if got := e.VisitInOneOfComparison(ctx); got != false {
		t.Fatalf("got %v, want false", got)
	}
	if e.err == nil {
		t.Fatal("expected an error for an array that is neither numbers nor strings")
	}
}

func TestResolve(t *testing.T) {
	city := map[string]any{
		"pincode": "110092",
		"name":    "Bangalore",
	}
	data := map[string]any{
		"Rider": map[string]any{
			"age":     20,
			"city":    city,
			"phone":   nil,
			"tags":    []string{"new"},
			"numbers": []float64{40},
			"manager": nil,
		},
		"active": true,
	}

	tests := []struct {
		path string
		want any
	}{
		{"active", true},
		{"Rider.age", 20},
		{"Rider.city.name", "Bangalore"},
		{"Rider.city.pincode", "110092"},
		{"Rider.city", city},
		{"Rider.phone", nil},
		{"Rider.tags", []string{"new"}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, err := resolve(data, tt.path)
			if err != nil {
				t.Fatalf("resolve(%q): unexpected error: %v", tt.path, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("resolve(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestResolve_Error(t *testing.T) {
	data := map[string]any{
		"Rider": map[string]any{
			"age":     20,
			"city":    map[string]any{"name": "Bangalore"},
			"manager": nil,
		},
	}

	invalid := []string{
		``,
		`Driver`,
		`Driver.age`,
		`Rider.gender`,
		`Rider.city.pincode`,
		`Rider.age.value`,
		`Rider.manager.name`,
		`Rider.city.name.len`,
		`rider.age`,
	}
	for _, path := range invalid {
		t.Run(path, func(t *testing.T) {
			if got, err := resolve(data, path); err == nil {
				t.Fatalf("resolve(%q) = %v, expected error", path, got)
			}
		})
	}
}

func TestResolve_NilData(t *testing.T) {
	if _, err := resolve(nil, "Rider.age"); err == nil {
		t.Fatal("resolve(nil, \"Rider.age\"): expected error, got nil")
	}
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  float64
	}{
		{"int", 20, 20},
		{"negative int", -5, -5},
		{"int32", int32(20), 20},
		{"int64", int64(20), 20},
		{"float32", float32(20.5), 20.5},
		{"float64", 20.5, 20.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toFloat64(tt.value)
			if err != nil {
				t.Fatalf("toFloat64(%v): unexpected error: %v", tt.value, err)
			}
			if got != tt.want {
				t.Fatalf("toFloat64(%v) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestToFloat64_Error(t *testing.T) {
	invalid := map[string]any{
		"string": "20",
		"bool":   true,
		"nil":    nil,
		"uint":   uint(20),
		"map":    map[string]any{},
	}
	for name, value := range invalid {
		t.Run(name, func(t *testing.T) {
			if got, err := toFloat64(value); err == nil {
				t.Fatalf("toFloat64(%v) = %v, expected error", value, got)
			}
		})
	}
}
