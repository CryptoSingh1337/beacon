package rules

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/antlr4-go/antlr/v4"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

type errorCollector struct {
	*antlr.DefaultErrorListener
	errs []error
}

func (c *errorCollector) SyntaxError(
	_ antlr.Recognizer, _ any, line, column int, msg string, _ antlr.RecognitionException,
) {
	c.errs = append(c.errs, fmt.Errorf("line %d:%d %s", line, column, msg))
}

func Compile(expression string) (*Rule, error) {
	collector := &errorCollector{DefaultErrorListener: antlr.NewDefaultErrorListener()}

	input := antlr.NewInputStream(expression)
	lexer := ruleparser.NewRuleLexer(input)
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(collector)

	tokens := antlr.NewCommonTokenStream(
		lexer,
		antlr.TokenDefaultChannel,
	)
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
	return &Rule{
		expression: expression,
		tree:       tree,
	}, nil
}
