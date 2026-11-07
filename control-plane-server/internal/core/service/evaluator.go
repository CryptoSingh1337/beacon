package service

import (
	"context"
	"fmt"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type EvaluatorDomainService struct {
	engine port.EvaluationEngine
}

func NewEvaluatorDomainService(engine port.EvaluationEngine) *EvaluatorDomainService {
	return &EvaluatorDomainService{engine: engine}
}

func (s *EvaluatorDomainService) Evaluate(ctx context.Context, query domain.EvaluateQuery) (bool, error) {
	inspection, err := s.engine.Inspect(ctx, query.Rule)
	if err != nil {
		return false, err
	}
	if len(inspection.Segments) > 0 {
		return false, fmt.Errorf("%w: segments can't be used here", domain.ErrInvalidInput)
	}
	result := s.engine.Evaluate(ctx, domain.EvaluationInput{Rules: []domain.FlagRule{{Expression: &query.Rule}}, Data: query.Data}).Rules[0]
	return result.Matched, result.Err
}
