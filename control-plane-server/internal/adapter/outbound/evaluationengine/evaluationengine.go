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
	result, err := e.engine.Evaluate(rule, data)
	switch {
	case errors.Is(err, evalengine.ErrSyntax):
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	case errors.Is(err, evalengine.ErrUnknownIdentifier), errors.Is(err, evalengine.ErrTypeMismatch):
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidData, err)
	}
	return result, err
}

func (e *Engine) Validate(_ context.Context, rule string) error {
	if err := e.engine.Validate(rule); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	return nil
}
