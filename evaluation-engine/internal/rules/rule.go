package rules

import (
	"log/slog"
)

type Expression struct {
	expression string
	root       node
}

func (r *Expression) Expression() string {
	return r.expression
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
	slog.Debug("evaluating rule", "expression", r.expression)

	value, err := r.root.evaluate(data)
	if err != nil {
		slog.Debug("rule evaluation failed",
			"expression", r.expression,
			"error", err,
		)
		return false, err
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
