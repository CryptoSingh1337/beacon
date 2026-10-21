package service

import "github.com/CryptoSingh1337/beacon/control-plane/internal/core/port"

type Dependencies struct {
	Repositories     port.Repositories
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
		Auth: NewAuthDomainService(
			deps.Repositories.UserRepository,
			deps.Repositories.UserIdentityRepository,
			deps.Repositories.UserMetadataRepository,
			deps.PasswordHasher,
		),
	}
}
