package rules

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

const (
	maxExpressionLength = 16 * 1024
	maxNestingDepth     = 64
)

type errorCollector struct {
	*antlr.DefaultErrorListener
	errs []error
}

func (c *errorCollector) SyntaxError(
	_ antlr.Recognizer, offendingSymbol any, line, column int, msg string, _ antlr.RecognitionException,
) {
	if token, ok := offendingSymbol.(antlr.Token); ok && token.GetTokenType() == ruleparser.RuleParserRESERVED_VARIABLE {
		msg = fmt.Sprintf("%s uses a reserved word", token.GetText())
	}
	c.errs = append(c.errs, fmt.Errorf("line %d:%d %s", line, column, msg))
}

func CompileRule(rule Rule) (*CompiledRule, error) {
	compiledRule := &CompiledRule{id: rule.Id, version: rule.Version}
	if rule.Expression == "" {
		return compiledRule, nil
	}
	expression, err := Compile(rule.Expression)
	if err != nil {
		return nil, err
	}
	compiledRule.expression = expression
	compiledRule.segments = expression.Segments()
	return compiledRule, nil
}

func CompileSegment(segment Segment) (*CompiledRule, error) {
	compiledRule, err := CompileRule(Rule{Id: segment.Id, Expression: segment.Expression, Version: segment.Version})
	if err != nil {
		return nil, err
	}
	if len(compiledRule.segments) > 0 {
		return nil, fmt.Errorf("%w: %s: a segment can't refer to another segment", ErrUnknownSegment, compiledRule.segments[0])
	}
	return compiledRule, nil
}

func Compile(expression string) (*Expression, error) {
	if len(expression) > maxExpressionLength {
		return nil, fmt.Errorf("%w: expression is longer than %d bytes", ErrSyntax, maxExpressionLength)
	}
	collector := &errorCollector{DefaultErrorListener: antlr.NewDefaultErrorListener()}

	input := antlr.NewInputStream(expression)
	lexer := ruleparser.NewRuleLexer(input)
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(collector)

	tokens := antlr.NewCommonTokenStream(
		lexer,
		antlr.TokenDefaultChannel,
	)
	if nestingDepth(tokens) > maxNestingDepth {
		return nil, fmt.Errorf("%w: parentheses nest deeper than %d", ErrSyntax, maxNestingDepth)
	}
	p := ruleparser.NewRuleParser(tokens)
	p.RemoveErrorListeners()
	p.AddErrorListener(collector)

	tree := p.Root()
	if len(collector.errs) > 0 {
		err := fmt.Errorf("invalid expression %q: %w: %w", expression, ErrSyntax, errors.Join(collector.errs...))
		slog.Debug("rule compilation failed", "expression", expression, "error", err)
		return nil, err
	}
	root, err := buildOr(tree.Or_expr())
	if err != nil {
		err = fmt.Errorf("invalid expression %q: %w: %w", expression, ErrSyntax, err)
		slog.Debug("rule compilation failed", "expression", expression, "error", err)
		return nil, err
	}

	slog.Debug("rule compiled", "expression", expression)
	return &Expression{
		expression: expression,
		root:       root,
	}, nil
}

func nestingDepth(tokens *antlr.CommonTokenStream) int {
	tokens.Fill()
	depth, deepest := 0, 0
	for _, token := range tokens.GetAllTokens() {
		switch token.GetText() {
		case "(":
			depth++
			deepest = max(deepest, depth)
		case ")":
			depth--
		}
	}
	return deepest
}

func buildOr(ctx ruleparser.IOr_exprContext) (node, error) {
	or, ok := ctx.(*ruleparser.OrExpressionContext)
	if !ok {
		return nil, fmt.Errorf("unsupported expression %T", ctx)
	}
	operands := make([]node, 0, len(or.AllAnd_expr()))
	for _, child := range or.AllAnd_expr() {
		operand, err := buildAnd(child)
		if err != nil {
			return nil, err
		}
		operands = append(operands, operand)
	}
	if len(operands) == 1 {
		return operands[0], nil
	}
	return orNode{operands: operands}, nil
}

func buildAnd(ctx ruleparser.IAnd_exprContext) (node, error) {
	and, ok := ctx.(*ruleparser.AndExpressionContext)
	if !ok {
		return nil, fmt.Errorf("unsupported expression %T", ctx)
	}
	operands := make([]node, 0, len(and.AllUnary_expr()))
	for _, child := range and.AllUnary_expr() {
		operand, err := buildUnary(child)
		if err != nil {
			return nil, err
		}
		operands = append(operands, operand)
	}
	if len(operands) == 1 {
		return operands[0], nil
	}
	return andNode{operands: operands}, nil
}

func buildUnary(ctx ruleparser.IUnary_exprContext) (node, error) {
	switch unary := ctx.(type) {
	case *ruleparser.NotExpressionContext:
		operand, err := buildOr(unary.Or_expr())
		if err != nil {
			return nil, err
		}
		return notNode{operand: operand}, nil
	case *ruleparser.ParenthesizedExpressionContext:
		return buildOr(unary.Or_expr())
	case *ruleparser.SegmentExpressionContext:
		return buildSegment(unary)
	case *ruleparser.ComparisonExpressionContext:
		return buildComparison(unary.Comparison())
	default:
		return nil, fmt.Errorf("unsupported expression %T", ctx)
	}
}

func buildSegment(ctx *ruleparser.SegmentExpressionContext) (node, error) {
	token := ctx.STRING().GetSymbol()
	if strings.Contains(token.GetText(), `\`) {
		return nil, fmt.Errorf("segment key %s can't contain escapes", token.GetText())
	}
	key, err := stringLiteral(token)
	if err != nil {
		return nil, err
	}
	return segmentNode{key: key}, nil
}

func buildComparison(ctx ruleparser.IComparisonContext) (node, error) {
	switch comparison := ctx.(type) {
	case *ruleparser.NumberComparisonContext:
		return buildNumberComparison(comparison)
	case *ruleparser.StringComparisonContext:
		value, err := stringLiteral(comparison.STRING().GetSymbol())
		if err != nil {
			return nil, err
		}
		return stringComparison{path: comparison.VARIABLE().GetText(), value: value}, nil
	case *ruleparser.BooleanComparisonContext:
		return booleanComparison{path: comparison.VARIABLE().GetText(), value: comparison.BOOLEAN().GetText() == "true"}, nil
	case *ruleparser.InOneOfComparisonContext:
		return buildInOneOf(comparison.VARIABLE().GetText(), comparison.Array_value())
	case *ruleparser.InAllOfComparisonContext:
		return buildInAllOf(comparison.VARIABLE().GetText(), comparison.Array_value())
	default:
		return nil, fmt.Errorf("unsupported comparison %T", ctx)
	}
}

func buildNumberComparison(ctx *ruleparser.NumberComparisonContext) (node, error) {
	path := ctx.VARIABLE().GetText()
	var operator string
	switch {
	case ctx.GT() != nil:
		operator = ">"
	case ctx.LT() != nil:
		operator = "<"
	case ctx.GTE() != nil:
		operator = ">="
	case ctx.LTE() != nil:
		operator = "<="
	case ctx.EQ() != nil:
		operator = "=="
	default:
		return nil, fmt.Errorf("unsupported numeric operator for %q", path)
	}
	value, err := numberLiteral(ctx.NUMBER().GetSymbol())
	if err != nil {
		return nil, err
	}
	return numberComparison{path: path, operator: operator, value: value}, nil
}

func buildInOneOf(path string, ctx ruleparser.IArray_valueContext) (node, error) {
	switch array := ctx.(type) {
	case *ruleparser.NumberArrayContext:
		values, err := numberLiterals(array.GetValues())
		if err != nil {
			return nil, err
		}
		return numberOneOf{path: path, values: values, set: setOf(values)}, nil
	case *ruleparser.StringArrayContext:
		values, err := stringLiterals(array.GetValues())
		if err != nil {
			return nil, err
		}
		return stringOneOf{path: path, values: values, set: setOf(values)}, nil
	default:
		return nil, fmt.Errorf("unsupported array for %q", path)
	}
}

func buildInAllOf(path string, ctx ruleparser.IArray_valueContext) (node, error) {
	switch array := ctx.(type) {
	case *ruleparser.NumberArrayContext:
		values, err := numberLiterals(array.GetValues())
		if err != nil {
			return nil, err
		}
		return numberAllOf{path: path, values: values}, nil
	case *ruleparser.StringArrayContext:
		values, err := stringLiterals(array.GetValues())
		if err != nil {
			return nil, err
		}
		return stringAllOf{path: path, values: values}, nil
	default:
		return nil, fmt.Errorf("unsupported array for %q", path)
	}
}

func numberLiteral(token antlr.Token) (float64, error) {
	value, err := strconv.ParseFloat(token.GetText(), 64)
	if err != nil {
		return 0, fmt.Errorf("%s is out of range", token.GetText())
	}
	return value, nil
}

func stringLiteral(token antlr.Token) (string, error) {
	value, err := strconv.Unquote(token.GetText())
	if err != nil {
		return "", fmt.Errorf("%s has an invalid escape", token.GetText())
	}
	return value, nil
}

func numberLiterals(tokens []antlr.Token) ([]float64, error) {
	values := make([]float64, len(tokens))
	for i, token := range tokens {
		value, err := numberLiteral(token)
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	return values, nil
}

func stringLiterals(tokens []antlr.Token) ([]string, error) {
	values := make([]string, len(tokens))
	for i, token := range tokens {
		value, err := stringLiteral(token)
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	return values, nil
}

func setOf[T comparable](values []T) map[T]struct{} {
	set := make(map[T]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}
