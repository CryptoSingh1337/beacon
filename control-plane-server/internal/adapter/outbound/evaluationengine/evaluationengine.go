package evaluationengine

import (
	"context"
	"errors"
	"fmt"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
)

type Engine struct {
	engine *evalengine.Engine
}

func New(engine *evalengine.Engine) *Engine {
	return &Engine{engine: engine}
}

func (e *Engine) Inspect(_ context.Context, rule string) (domain.RuleInspection, error) {
	inspection, err := e.engine.Inspect(rule)
	if err != nil {
		return domain.RuleInspection{}, fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	attributes := make([]domain.RuleAttribute, 0, len(inspection.Attributes))
	for _, attribute := range inspection.Attributes {
		attributes = append(attributes, domain.RuleAttribute{Path: attribute.Path, Type: domain.ContextAttributeType(attribute.Type), Values: attribute.Values})
	}
	return domain.RuleInspection{Attributes: attributes, Segments: inspection.Segments}, nil
}

func (e *Engine) Evaluate(_ context.Context, input domain.EvaluationInput) domain.RuleEvaluation {
	engineInput := evalengine.Input{
		Rules:    make([]evalengine.Rule, 0, len(input.Rules)),
		Segments: make([]evalengine.Segment, 0, len(input.Segments)),
		Data:     input.Data,
	}
	for _, rule := range input.Rules {
		engineRule := evalengine.Rule{Id: rule.Id}
		if rule.Expression != nil {
			engineRule.Expression = *rule.Expression
		}
		engineInput.Rules = append(engineInput.Rules, engineRule)
	}
	for _, segment := range input.Segments {
		engineInput.Segments = append(engineInput.Segments, evalengine.Segment{Key: segment.Key, Expression: segment.Expression})
	}
	if input.Rollout != nil {
		engineInput.Rollout = &evalengine.Rollout{Seed: input.Rollout.Seed, Attribute: input.Rollout.Attribute, Percentage: input.Rollout.Percentage}
	}

	evaluation := e.engine.Evaluate(engineInput)
	results := make([]domain.RuleResult, 0, len(evaluation.Rules))
	for _, result := range evaluation.Rules {
		results = append(results, domain.RuleResult{Id: result.Id, Matched: result.Matched, Err: domainError(result.Err)})
	}
	ruleEvaluation := domain.RuleEvaluation{RuleId: evaluation.RuleId, Rules: results}
	if evaluation.Rollout != nil {
		ruleEvaluation.Rollout = &domain.RolloutEvaluation{Bucket: float64(evaluation.Rollout.Bucket) / 100, Included: evaluation.Rollout.Included, Err: domainError(evaluation.Rollout.Err)}
	}
	return ruleEvaluation
}

func domainError(err error) error {
	switch {
	case errors.Is(err, evalengine.ErrSyntax), errors.Is(err, evalengine.ErrUnknownSegment):
		return fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	case errors.Is(err, evalengine.ErrUnknownIdentifier), errors.Is(err, evalengine.ErrTypeMismatch):
		return fmt.Errorf("%w: %w", domain.ErrInvalidData, err)
	}
	return err
}
