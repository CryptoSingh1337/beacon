package evaluationengine

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
	result := e.engine.Evaluate([]evalengine.Rule{{Expression: rule}}, nil, data).Rules[0]
	if result.Err != nil {
		return false, domainError(result.Err)
	}
	return result.Matched, nil
}

func (e *Engine) EvaluateRules(_ context.Context, flagId uint64, rules []domain.FlagRule, version uint64, segments []domain.Segment, data map[string]any) domain.RuleEvaluation {
	prefix := fmt.Sprintf("%d/", flagId)
	engineRules := make([]evalengine.Rule, 0, len(rules))
	for _, rule := range rules {
		engineRule := evalengine.Rule{Id: prefix + rule.Id, Version: version}
		if rule.Expression != nil {
			engineRule.Expression = *rule.Expression
		}
		engineRules = append(engineRules, engineRule)
	}
	engineSegments := make([]evalengine.Segment, 0, len(segments))
	for _, segment := range segments {
		engineSegments = append(engineSegments, evalengine.Segment{Id: fmt.Sprintf("segment/%d", segment.Id), Key: segment.Key, Expression: segment.Expression, Version: segment.Version})
	}
	evaluation := e.engine.Evaluate(engineRules, engineSegments, data)
	results := make([]domain.RuleResult, 0, len(evaluation.Rules))
	for _, result := range evaluation.Rules {
		results = append(results, domain.RuleResult{Id: strings.TrimPrefix(result.Id, prefix), Matched: result.Matched, Err: domainError(result.Err)})
	}
	return domain.RuleEvaluation{RuleId: strings.TrimPrefix(evaluation.RuleId, prefix), Rules: results}
}

func (e *Engine) Rollout(_ context.Context, seed string, attribute string, percentage float64, data map[string]any) domain.RolloutEvaluation {
	result := e.engine.Rollout(evalengine.Rollout{Seed: seed, Attribute: attribute, Percentage: percentage}, data)
	return domain.RolloutEvaluation{Bucket: float64(result.Bucket) / 100, Included: result.Included, Err: domainError(result.Err)}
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

func (e *Engine) Validate(_ context.Context, rule string) error {
	if err := e.engine.Validate(rule); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	return nil
}

func (e *Engine) Attributes(_ context.Context, rule string) ([]domain.RuleAttribute, error) {
	attributes, err := e.engine.Attributes(rule)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	result := make([]domain.RuleAttribute, 0, len(attributes))
	for _, attribute := range attributes {
		result = append(result, domain.RuleAttribute{Path: attribute.Path, Type: domain.ContextAttributeType(attribute.Type), Values: attribute.Values})
	}
	return result, nil
}

func (e *Engine) Segments(_ context.Context, rule string) ([]string, error) {
	segments, err := e.engine.Segments(rule)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	return segments, nil
}
