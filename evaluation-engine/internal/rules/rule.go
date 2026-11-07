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

type Segment struct {
	Id         string
	Key        string
	Expression string
	Version    uint64
}

type CompiledRule struct {
	id         string
	expression *Expression
	version    uint64
	segments   []string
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
	return r.evaluate(scope{data: data})
}

func (r *Expression) evaluate(in scope) (bool, error) {
	slog.Debug("evaluating rule", "expression", r.expression)

	value, err := r.root.evaluate(in)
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

func (compiledRule *CompiledRule) Evaluate(data map[string]any, segments *SegmentSet) (bool, error) {
	if compiledRule.expression == nil {
		return true, nil
	}
	if err := segments.check(compiledRule.segments); err != nil {
		return false, err
	}
	return compiledRule.expression.evaluate(scope{data: data, segments: segments})
}
