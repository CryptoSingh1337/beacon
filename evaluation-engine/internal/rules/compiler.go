package rules

import (
	"errors"
	"fmt"
	"log/slog"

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

	slog.Debug("rule compiled", "expression", expression)
	return &Expression{
		expression: expression,
		tree:       tree,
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
