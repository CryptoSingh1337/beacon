package service

import (
	"context"
	"errors"
	"fmt"

	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

type Evaluator struct {
	engine *evalengine.EvaluationEngine
}

func NewEvaluator(engine *evalengine.EvaluationEngine) *Evaluator {
	return &Evaluator{engine: engine}
}

func (s *Evaluator) Evaluate(_ context.Context, rule string, data map[string]any) (bool, error) {
	result, err := s.engine.Evaluate(rule, data)
	switch {
	case errors.Is(err, evalengine.ErrSyntax):
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	case errors.Is(err, evalengine.ErrUnknownIdentifier), errors.Is(err, evalengine.ErrTypeMismatch):
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidData, err)
	}
	return result, err
}
