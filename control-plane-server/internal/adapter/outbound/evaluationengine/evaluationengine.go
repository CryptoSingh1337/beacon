package evaluationengine

import (
	"context"
	"errors"
	"fmt"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
)

type Engine struct {
	engine *evalengine.EvaluationEngine
}

func New(engine *evalengine.EvaluationEngine) *Engine {
	return &Engine{engine: engine}
}

func (e *Engine) Evaluate(_ context.Context, rule string, data map[string]any) (bool, error) {
	result := e.engine.Evaluate([]evalengine.Rule{{Expression: rule}}, data).Rules[0]
	if result.Err != nil {
		return false, domainError(result.Err)
	}
	return result.Matched, nil
}

func (e *Engine) EvaluateRules(_ context.Context, rules []domain.FlagRule, version uint64, data map[string]any) domain.RuleEvaluation {
	engineRules := make([]evalengine.Rule, 0, len(rules))
	for _, rule := range rules {
		engineRule := evalengine.Rule{Id: rule.Id, Version: version}
		if rule.Expression != nil {
			engineRule.Expression = *rule.Expression
		}
		engineRules = append(engineRules, engineRule)
	}
	evaluation := e.engine.Evaluate(engineRules, data)
	results := make([]domain.RuleResult, 0, len(evaluation.Rules))
	for _, result := range evaluation.Rules {
		var err error
		if result.Err != nil {
			err = domainError(result.Err)
		}
		results = append(results, domain.RuleResult{Id: result.Id, Matched: result.Matched, Err: err})
	}
	return domain.RuleEvaluation{RuleId: evaluation.RuleId, Rules: results}
}

func domainError(err error) error {
	switch {
	case errors.Is(err, evalengine.ErrSyntax):
		return fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	case errors.Is(err, evalengine.ErrUnknownIdentifier), errors.Is(err, evalengine.ErrTypeMismatch):
		return fmt.Errorf("%w: %w", domain.ErrInvalidData, err)
	}
	return err
}

func (e *Engine) Validate(_ context.Context, rule string) error {
	if err := e.engine.Validate(rule); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	return nil
}
