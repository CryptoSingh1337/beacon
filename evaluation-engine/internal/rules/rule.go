package rules

import (
	"fmt"
	"log/slog"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

type CompiledRule struct {
	Expression string
	Tree       ruleparser.IRootContext
}

// treeValue renders the parse tree only when the log record is actually
// emitted, so building the string costs nothing when debug logging is off.
type treeValue struct {
	tree ruleparser.IRootContext
}

func (v treeValue) LogValue() slog.Value {
	p := v.tree.GetParser()
	return slog.StringValue(v.tree.ToStringTree(p.GetRuleNames(), p))
}

func (r *CompiledRule) Evaluate(data map[string]any) (bool, error) {
	evaluator := NewEvaluator(data)

	slog.Debug("evaluating rule",
		"expression", r.Expression,
		"tree", treeValue{r.Tree},
	)

	result := evaluator.Visit(r.Tree)

	if evaluator.Err != nil {
		slog.Debug("rule evaluation failed",
			"expression", r.Expression,
			"error", evaluator.Err,
		)
		return false, evaluator.Err
	}

	value, ok := result.(bool)
	if !ok {
		return false, fmt.Errorf(
			"rule evaluation did not return a boolean",
		)
	}

	slog.Debug("rule evaluated",
		"expression", r.Expression,
		"result", value,
	)

	return value, nil
}
