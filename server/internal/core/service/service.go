package service

import "github.com/CryptoSingh1337/beacon/server/internal/core/port"

type Dependencies struct {
	EvaluationEngine       port.EvaluationEngine
	UserRepository         port.UserRepository
	UserIdentityRepository port.UserIdentityRepository
	PasswordHasher         port.PasswordHasher
}

type Services struct {
	Evaluator *EvaluatorDomainService
	Auth      *AuthDomainService
}

func New(deps Dependencies) Services {
	return Services{
		Evaluator: NewEvaluatorDomainService(deps.EvaluationEngine),
		Auth:      NewAuthDomainService(deps.UserRepository, deps.UserIdentityRepository, deps.PasswordHasher),
	}
}
