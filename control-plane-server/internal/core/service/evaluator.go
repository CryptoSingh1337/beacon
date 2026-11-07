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
	segments, err := s.engine.Segments(ctx, query.Rule)
	if err != nil {
		return false, err
	}
	if len(segments) > 0 {
		return false, fmt.Errorf("%w: segments can't be used here", domain.ErrInvalidInput)
	}
	return s.engine.Evaluate(ctx, query.Rule, query.Data)
}
