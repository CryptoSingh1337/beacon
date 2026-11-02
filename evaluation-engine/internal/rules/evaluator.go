package rules

import (
	"fmt"
	"log/slog"
	"reflect"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

func resolve(data map[string]any, path string) (any, error) {
	var current any = data

	for part := range strings.SplitSeq(path, ".") {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf(
				"cannot resolve %q: %q is not an object: %w",
				path, part, ErrTypeMismatch,
			)
		}

		value, exists := obj[part]
		if !exists {
			return nil, fmt.Errorf("%w: %s", ErrUnknownIdentifier, path)
		}

		current = value
	}
	return current, nil
}

type textValue struct {
	tree antlr.ParseTree
}

func (v textValue) LogValue() slog.Value {
	return slog.StringValue(v.tree.GetText())
}

type evaluator struct {
	*ruleparser.BaseRuleVisitor
	data map[string]any
	err  error
}

func newEvaluator(data map[string]any) *evaluator {
	return &evaluator{
		BaseRuleVisitor: &ruleparser.BaseRuleVisitor{
			BaseParseTreeVisitor: &antlr.BaseParseTreeVisitor{},
		},
		data: data,
	}
}

func (e *evaluator) Visit(tree antlr.ParseTree) any {
	return tree.Accept(e)
}

func (e *evaluator) VisitRoot(ctx *ruleparser.RootContext) any {
	return e.Visit(ctx.Or_expr())
}

func (e *evaluator) VisitOrExpression(ctx *ruleparser.OrExpressionContext) any {
	for _, child := range ctx.AllAnd_expr() {
		result := e.Visit(child)
		value, ok := result.(bool)
		if !ok {
			return false
		}
		if value {
			return true
		}
	}
	return false
}

func (e *evaluator) VisitAndExpression(
	ctx *ruleparser.AndExpressionContext,
) any {
	for _, child := range ctx.AllUnary_expr() {
		result := e.Visit(child)
		value, ok := result.(bool)
		if !ok {
			return false
		}
		if !value {
			return false
		}
	}
	return true
}

func (e *evaluator) VisitNotExpression(
	ctx *ruleparser.NotExpressionContext,
) any {
	result := e.Visit(ctx.Or_expr())
	value, ok := result.(bool)
	if !ok {
		return false
	}
	return !value
}

func (e *evaluator) VisitParenthesizedExpression(
	ctx *ruleparser.ParenthesizedExpressionContext,
) any {
	return e.Visit(ctx.Or_expr())
}

func (e *evaluator) VisitComparisonExpression(
	ctx *ruleparser.ComparisonExpressionContext,
) any {
	return e.Visit(ctx.Comparison())
}

func (e *evaluator) VisitNumberComparison(
	ctx *ruleparser.NumberComparisonContext,
) any {
	key := ctx.VARIABLE().GetText()

	raw, err := resolve(e.data, key)
	if err != nil {
		e.err = err
		return false
	}

	actual, err := toFloat64(raw)
	if err != nil {
		e.err = fmt.Errorf("variable %s: %w: %w", key, ErrTypeMismatch, err)
		return false
	}

	expected, err := strconv.ParseFloat(
		ctx.NUMBER().GetText(), 64,
	)
	if err != nil {
		e.err = err
		return false
	}

	var operator string
	var result bool
	switch {
	case ctx.GT() != nil:
		operator, result = ">", actual > expected
	case ctx.LT() != nil:
		operator, result = "<", actual < expected
	case ctx.GTE() != nil:
		operator, result = ">=", actual >= expected
	case ctx.LTE() != nil:
		operator, result = "<=", actual <= expected
	case ctx.EQ() != nil:
		operator, result = "==", actual == expected
	default:
		e.err = fmt.Errorf("unsupported numeric operator")
		return false
	}

	slog.Debug("number comparison",
		"identifier", key,
		"actual", actual,
		"operator", operator,
		"expected", expected,
		"result", result,
	)
	return result
}

func (e *evaluator) VisitStringComparison(
	ctx *ruleparser.StringComparisonContext,
) any {
	key := ctx.VARIABLE().GetText()

	actual, err := resolve(e.data, key)
	if err != nil {
		e.err = err
		return false
	}

	expected, err := strconv.Unquote(
		ctx.STRING().GetText(),
	)
	if err != nil {
		e.err = err
		return false
	}

	value, ok := actual.(string)
	if !ok {
		e.err = fmt.Errorf(
			"variable %s must be a string, got %T: %w",
			key, actual, ErrTypeMismatch,
		)
		return false
	}

	result := value == expected
	slog.Debug("string comparison",
		"identifier", key,
		"actual", value,
		"expected", expected,
		"result", result,
	)
	return result
}

func (e *evaluator) VisitBooleanComparison(
	ctx *ruleparser.BooleanComparisonContext,
) any {
	key := ctx.VARIABLE().GetText()

	actual, err := resolve(e.data, key)
	if err != nil {
		e.err = err
		return false
	}

	expected, err := strconv.ParseBool(ctx.BOOLEAN().GetText())
	if err != nil {
		e.err = err
		return false
	}

	value, ok := actual.(bool)
	if !ok {
		e.err = fmt.Errorf(
			"variable %s must be a boolean, got %T: %w",
			key, actual, ErrTypeMismatch,
		)
		return false
	}
	result := value == expected
	slog.Debug("boolean comparison",
		"identifier", key,
		"actual", value,
		"expected", expected,
		"result", result,
	)
	return result
}

func (e *evaluator) VisitInOneOfComparison(
	ctx *ruleparser.InOneOfComparisonContext,
) any {
	key := ctx.VARIABLE().GetText()

	raw, err := resolve(e.data, key)
	if err != nil {
		e.err = err
		return false
	}

	var actual any
	var result bool
	switch array := ctx.Array_value().(type) {
	case *ruleparser.NumberArrayContext:
		value, err := toFloat64(raw)
		if err != nil {
			e.err = fmt.Errorf("variable %s: %w: %w", key, ErrTypeMismatch, err)
			return false
		}
		actual = value

		for _, token := range array.GetValues() {
			expected, err := strconv.ParseFloat(token.GetText(), 64)
			if err != nil {
				e.err = err
				return false
			}
			if value == expected {
				result = true
				break
			}
		}
	case *ruleparser.StringArrayContext:
		value, ok := raw.(string)
		if !ok {
			e.err = fmt.Errorf(
				"variable %s must be a string, got %T: %w",
				key, raw, ErrTypeMismatch,
			)
			return false
		}
		actual = value

		for _, token := range array.GetValues() {
			expected, err := strconv.Unquote(token.GetText())
			if err != nil {
				e.err = err
				return false
			}
			if value == expected {
				result = true
				break
			}
		}
	default:
		e.err = fmt.Errorf("unsupported array for %q", key)
		return false
	}

	slog.Debug("in one of comparison",
		"identifier", key,
		"actual", actual,
		"expected", textValue{ctx.Array_value()},
		"result", result,
	)
	return result
}

func (e *evaluator) VisitInAllOfComparison(
	ctx *ruleparser.InAllOfComparisonContext,
) any {
	key := ctx.VARIABLE().GetText()

	raw, err := resolve(e.data, key)
	if err != nil {
		e.err = err
		return false
	}
	var actual any
	var result bool
	switch array := ctx.Array_value().(type) {
	case *ruleparser.NumberArrayContext:
		value, err := toFloat64Slice(raw)
		if err != nil {
			e.err = fmt.Errorf("variable %s: %w: %w", key, ErrTypeMismatch, err)
			return false
		}
		actual = value
		expected, err := parseNumberTokens(array.GetValues())
		if err != nil {
			e.err = err
			return false
		}
		result = containsAll(value, expected)
	case *ruleparser.StringArrayContext:
		value, err := toStringSlice(raw)
		if err != nil {
			e.err = fmt.Errorf("variable %s: %w: %w", key, ErrTypeMismatch, err)
			return false
		}
		actual = value
		expected, err := parseStringTokens(array.GetValues())
		if err != nil {
			e.err = err
			return false
		}
		result = containsAll(value, expected)
	default:
		e.err = fmt.Errorf("unsupported array for %q", key)
		return false
	}

	slog.Debug("in all of comparison",
		"identifier", key,
		"actual", actual,
		"expected", textValue{ctx.Array_value()},
		"result", result,
	)
	return result
}

func toFloat64(value any) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float32:
		return float64(v), nil
	case float64:
		return v, nil
	default:
		return 0, fmt.Errorf("expected a number, got %T", value)
	}
}

func toFloat64Slice(value any) ([]float64, error) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) {
		return nil, fmt.Errorf("expected an array or slice, got %T", value)
	}
	result := make([]float64, v.Len())
	for i := 0; i < v.Len(); i++ {
		n, err := toFloat64(v.Index(i).Interface())
		if err != nil {
			return nil, fmt.Errorf("element at index %d: %w", i, err)
		}
		result[i] = n
	}
	return result, nil
}

func toStringSlice(value any) ([]string, error) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) {
		return nil, fmt.Errorf("expected an array or slice, got %T", value)
	}
	result := make([]string, v.Len())
	for i := 0; i < v.Len(); i++ {
		element := v.Index(i).Interface()
		s, ok := element.(string)
		if !ok {
			return nil, fmt.Errorf("element at index %d: expected a string, got %T", i, element)
		}
		result[i] = s
	}
	return result, nil
}

func parseNumberTokens(tokens []antlr.Token) ([]float64, error) {
	result := make([]float64, len(tokens))
	for i, token := range tokens {
		n, err := strconv.ParseFloat(token.GetText(), 64)
		if err != nil {
			return nil, err
		}
		result[i] = n
	}
	return result, nil
}

func parseStringTokens(tokens []antlr.Token) ([]string, error) {
	result := make([]string, len(tokens))
	for i, token := range tokens {
		s, err := strconv.Unquote(token.GetText())
		if err != nil {
			return nil, err
		}
		result[i] = s
	}
	return result, nil
}

func containsAll[T comparable](actual, expected []T) bool {
	present := make(map[T]struct{}, len(actual))
	for _, v := range actual {
		present[v] = struct{}{}
	}

	for _, v := range expected {
		if _, ok := present[v]; !ok {
			return false
		}
	}
	return true
}
