package evalengine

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

func compile(text string) (*expression, error) {
	root, err := parse(text)
	if err != nil {
		slog.Debug("rule compilation failed", "expression", text, "error", err)
		return nil, err
	}
	return &expression{root: root, segments: segmentKeys(root)}, nil
}

func parse(text string) (node, error) {
	if len(text) > maxExpressionLength {
		return nil, fmt.Errorf("%w: expression is longer than %d bytes", ErrSyntax, maxExpressionLength)
	}
	collector := &errorCollector{DefaultErrorListener: antlr.NewDefaultErrorListener()}

	lexer := ruleparser.NewRuleLexer(antlr.NewInputStream(text))
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(collector)

	tokens := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	if nestingDepth(tokens) > maxNestingDepth {
		return nil, fmt.Errorf("%w: parentheses nest deeper than %d", ErrSyntax, maxNestingDepth)
	}
	parser := ruleparser.NewRuleParser(tokens)
	parser.RemoveErrorListeners()
	parser.AddErrorListener(collector)

	tree := parser.Root()
	if len(collector.errs) > 0 {
		return nil, fmt.Errorf("invalid expression %q: %w: %w", text, ErrSyntax, errors.Join(collector.errs...))
	}
	root, err := buildOr(tree.Or_expr())
	if err != nil {
		return nil, fmt.Errorf("invalid expression %q: %w: %w", text, ErrSyntax, err)
	}
	return root, nil
}

func nestingDepth(tokens *antlr.CommonTokenStream) int {
	tokens.Fill()
	depth, deepest := 0, 0
	for _, token := range tokens.GetAllTokens() {
		switch token.GetTokenType() {
		case ruleparser.RuleLexerLPAREN:
			depth++
			deepest = max(deepest, depth)
		case ruleparser.RuleLexerRPAREN:
			depth--
		}
	}
	return deepest
}

func buildOr(ctx ruleparser.IOr_exprContext) (node, error) {
	children := ctx.AllAnd_expr()
	if len(children) == 0 {
		return nil, fmt.Errorf("unsupported expression %T", ctx)
	}
	operands := make([]node, 0, len(children))
	for _, child := range children {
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
	children := ctx.AllUnary_expr()
	if len(children) == 0 {
		return nil, fmt.Errorf("unsupported expression %T", ctx)
	}
	operands := make([]node, 0, len(children))
	for _, child := range children {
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
	case *ruleparser.ComparisonContext:
		return buildComparison(unary)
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

func buildComparison(ctx *ruleparser.ComparisonContext) (node, error) {
	path := ctx.VARIABLE().GetText()
	switch {
	case ctx.GetQuantifier() != nil:
		return buildList(path, ctx.ALL() != nil, ctx.List())
	case ctx.STRING() != nil:
		value, err := stringLiteral(ctx.STRING().GetSymbol())
		if err != nil {
			return nil, err
		}
		return stringComparison{path: path, value: value}, nil
	case ctx.BOOLEAN() != nil:
		return booleanComparison{path: path, value: ctx.BOOLEAN().GetText() == "true"}, nil
	}
	return buildNumberComparison(path, ctx)
}

func buildNumberComparison(path string, ctx *ruleparser.ComparisonContext) (node, error) {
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

func buildList(path string, all bool, list ruleparser.IListContext) (node, error) {
	if numbers := list.GetNumbers(); len(numbers) > 0 {
		values, err := numberLiterals(numbers)
		if err != nil {
			return nil, err
		}
		if all {
			return numberAllOf{path: path, values: values}, nil
		}
		return numberOneOf{path: path, values: values, set: setOf(values)}, nil
	}
	if texts := list.GetStrings(); len(texts) > 0 {
		values, err := stringLiterals(texts)
		if err != nil {
			return nil, err
		}
		if all {
			return stringAllOf{path: path, values: values}, nil
		}
		return stringOneOf{path: path, values: values, set: setOf(values)}, nil
	}
	return nil, fmt.Errorf("unsupported array for %q", path)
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
