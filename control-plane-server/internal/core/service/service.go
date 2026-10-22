package service

import "github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"

type Dependencies struct {
	Repositories     port.Repositories
	EvaluationEngine port.EvaluationEngine
	PasswordHasher   port.PasswordHasher
}

type Services struct {
	Evaluator     *EvaluatorDomainService
	Auth          *AuthDomainService
	Authorization *AuthorizationDomainService
	Project       *ProjectDomainService
	Environment   *EnvironmentDomainService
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
		Authorization: NewAuthorizationDomainService(deps.Repositories.AccessRepository),
		Project: NewProjectDomainService(
			deps.Repositories.ProjectRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.AccessRepository,
		),
		Environment: NewEnvironmentDomainService(
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.AccessRepository,
		),
	}
}
