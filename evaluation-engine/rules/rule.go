package rules

import (
	"fmt"
	"log/slog"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

type Rule struct {
	expression string
	tree       ruleparser.IRootContext
}

func (r *Rule) Expression() string {
	return r.expression
}

type treeValue struct {
	tree ruleparser.IRootContext
}

func (v treeValue) LogValue() slog.Value {
	p := v.tree.GetParser()
	return slog.StringValue(v.tree.ToStringTree(p.GetRuleNames(), p))
}

func (r *Rule) Evaluate(data map[string]any) (bool, error) {
	e := newEvaluator(data)

	slog.Debug("evaluating rule",
		"expression", r.expression,
		"tree", treeValue{r.tree},
	)

	result := e.Visit(r.tree)

	if e.err != nil {
		slog.Debug("rule evaluation failed",
			"expression", r.expression,
			"error", e.err,
		)
		return false, e.err
	}

	value, ok := result.(bool)
	if !ok {
		return false, fmt.Errorf(
			"rule evaluation did not return a boolean",
		)
	}

	slog.Debug("rule evaluated",
		"expression", r.expression,
		"result", value,
	)

	return value, nil
}
