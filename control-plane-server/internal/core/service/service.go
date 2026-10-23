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
	Invitation    *InvitationDomainService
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
		Authorization: NewAuthorizationDomainService(
			deps.Repositories.ProjectRepository,
			deps.Repositories.AccessRepository,
		),
		Project: NewProjectDomainService(
			deps.Repositories.ProjectRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.AccessRepository,
			deps.Repositories.InvitationRepository,
		),
		Environment: NewEnvironmentDomainService(
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.AccessRepository,
		),
		Invitation: NewInvitationDomainService(
			deps.Repositories.InvitationRepository,
			deps.Repositories.ProjectRepository,
			deps.Repositories.UserRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.AccessRepository,
		),
	}
}
