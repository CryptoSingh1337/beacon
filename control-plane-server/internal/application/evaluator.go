package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type EvaluatorApplicationService struct {
	evaluator *service.EvaluatorDomainService
}

func NewEvaluatorApplicationService(evaluator *service.EvaluatorDomainService) *EvaluatorApplicationService {
	return &EvaluatorApplicationService{evaluator: evaluator}
}

func (s *EvaluatorApplicationService) Evaluate(ctx context.Context, query domain.EvaluateQuery) (bool, error) {
	return s.evaluator.Evaluate(ctx, query)
}
