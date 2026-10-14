package rules

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

func Resolve(data map[string]any, path string) (any, error) {
	var current any = data

	for part := range strings.SplitSeq(path, ".") {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf(
				"cannot resolve %q: %q is not an object",
				path, part,
			)
		}

		value, exists := obj[part]
		if !exists {
			return nil, fmt.Errorf(
				"unknown identifier: %s", path,
			)
		}

		current = value
	}
	return current, nil
}

type Evaluator struct {
	*ruleparser.BaseRuleVisitor
	Data map[string]any
	Err  error
}

func NewEvaluator(data map[string]any) *Evaluator {
	return &Evaluator{
		BaseRuleVisitor: &ruleparser.BaseRuleVisitor{
			BaseParseTreeVisitor: &antlr.BaseParseTreeVisitor{},
		},
		Data: data,
	}
}

// Visit dispatches to the matching VisitXxx method via Accept. The embedded
// antlr.BaseParseTreeVisitor.Visit returns nil and never dispatches.
func (e *Evaluator) Visit(tree antlr.ParseTree) any {
	return tree.Accept(e)
}

// VisitRoot root : or_expr EOF
func (e *Evaluator) VisitRoot(ctx *ruleparser.RootContext) any {
	return e.Visit(ctx.Or_expr())
}

// VisitOrExpression or_expr : and_expr (OR and_expr)* # OrExpression
func (e *Evaluator) VisitOrExpression(ctx *ruleparser.OrExpressionContext) any {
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

// VisitAndExpression and_expr : unary_expr (AND unary_expr)* # AndExpression
func (e *Evaluator) VisitAndExpression(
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

// VisitNotExpression unary_expr : NOT '(' or_expr ')' # NotExpression
func (e *Evaluator) VisitNotExpression(
	ctx *ruleparser.NotExpressionContext,
) any {
	result := e.Visit(ctx.Or_expr())
	value, ok := result.(bool)
	if !ok {
		return false
	}
	return !value
}

// VisitParenthesizedExpression unary_expr : '(' or_expr ')' # ParenthesizedExpression
func (e *Evaluator) VisitParenthesizedExpression(
	ctx *ruleparser.ParenthesizedExpressionContext,
) any {
	return e.Visit(ctx.Or_expr())
}

// VisitComparisonExpression unary_expr : comparison # ComparisonExpression
func (e *Evaluator) VisitComparisonExpression(
	ctx *ruleparser.ComparisonExpressionContext,
) any {
	return e.Visit(ctx.Comparison())
}

func (e *Evaluator) VisitNumberComparison(
	ctx *ruleparser.NumberComparisonContext,
) any {
	key := ctx.Identifier().GetText()

	raw, err := Resolve(e.Data, key)
	if err != nil {
		e.Err = err
		return false
	}

	actual, err := toFloat64(raw)
	if err != nil {
		e.Err = fmt.Errorf("variable %s: %w", key, err)
		return false
	}

	expected, err := strconv.ParseFloat(
		ctx.Constant().GetText(), 64,
	)
	if err != nil {
		e.Err = err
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
		e.Err = fmt.Errorf("unsupported numeric operator")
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

func (e *Evaluator) VisitStringComparison(
	ctx *ruleparser.StringComparisonContext,
) any {
	key := ctx.Identifier().GetText()

	actual, err := Resolve(e.Data, key)
	if err != nil {
		e.Err = err
		return false
	}

	expected, err := strconv.Unquote(
		ctx.String_literal().GetText(),
	)
	if err != nil {
		e.Err = err
		return false
	}

	value, ok := actual.(string)
	if !ok {
		e.Err = fmt.Errorf(
			"variable %s must be a string, got %T",
			key, actual,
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
