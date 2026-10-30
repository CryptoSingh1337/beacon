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
	switch {
	case errors.Is(result.Err, evalengine.ErrSyntax):
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidRule, result.Err)
	case errors.Is(result.Err, evalengine.ErrUnknownIdentifier), errors.Is(result.Err, evalengine.ErrTypeMismatch):
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidData, result.Err)
	}
	return result.Matched, result.Err
}

func (e *Engine) Validate(_ context.Context, rule string) error {
	if err := e.engine.Validate(rule); err != nil {
		return fmt.Errorf("%w: %w", domain.ErrInvalidRule, err)
	}
	return nil
}
