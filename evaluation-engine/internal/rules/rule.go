package rules

import (
	"fmt"
	"log/slog"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

type Expression struct {
	expression string
	tree       ruleparser.IRootContext
}

func (r *Expression) Expression() string {
	return r.expression
}

type treeValue struct {
	tree ruleparser.IRootContext
}

func (v treeValue) LogValue() slog.Value {
	p := v.tree.GetParser()
	return slog.StringValue(v.tree.ToStringTree(p.GetRuleNames(), p))
}

type Rule struct {
	Id         string
	Expression string
	Version    uint64
}

type CompiledRule struct {
	id         string
	expression *Expression
	version    uint64
}

type Evaluation struct {
	Matched bool
	RuleId  string
	Rules   []RuleResult
}

type RuleResult struct {
	Id      string
	Matched bool
	Err     error
}

func (r *Expression) Evaluate(data map[string]any) (bool, error) {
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

func (compiledRule *CompiledRule) Id() string {
	return compiledRule.id
}

func (compiledRule *CompiledRule) Version() uint64 {
	return compiledRule.version
}

func (compiledRule *CompiledRule) Evaluate(data map[string]any) (bool, error) {
	if compiledRule.expression == nil {
		return true, nil
	}
	return compiledRule.expression.Evaluate(data)
}
