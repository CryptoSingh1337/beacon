package service

import (
	"github.com/CryptoSingh1337/beacon/server/internal/adapter/outbound/postgres"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

type Dependencies struct {
	Repositories     postgres.Repositories
	EvaluationEngine port.EvaluationEngine
	PasswordHasher   port.PasswordHasher
}

type Services struct {
	Evaluator *EvaluatorDomainService
	Auth      *AuthDomainService
}

func New(deps Dependencies) Services {
	return Services{
		Evaluator: NewEvaluatorDomainService(deps.EvaluationEngine),
		Auth:      NewAuthDomainService(deps.Repositories.UserRepository, deps.Repositories.UserIdentityRepository, deps.PasswordHasher),
	}
}
