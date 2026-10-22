package service

import (
	"context"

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
	return s.engine.Evaluate(ctx, query.Rule, query.Data)
}
