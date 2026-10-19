package service

import "github.com/CryptoSingh1337/beacon/server/internal/core/port"

type Dependencies struct {
	EvaluationEngine port.EvaluationEngine
}

type Services struct {
	Evaluator *EvaluatorDomainService
}

func New(deps Dependencies) Services {
	return Services{
		Evaluator: NewEvaluatorDomainService(deps.EvaluationEngine),
	}
}
