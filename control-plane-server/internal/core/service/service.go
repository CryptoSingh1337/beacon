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
	Flag          *FlagDomainService
	Invitation    *InvitationDomainService
	Member        *MemberDomainService
	ApiKey        *ApiKeyDomainService
	UserApiKey    *UserApiKeyDomainService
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
			deps.Repositories.AccessRepository,
			deps.Repositories.PermissionRepository,
		),
		Project: NewProjectDomainService(
			deps.Repositories.ProjectRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.FlagRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.AccessRepository,
			deps.Repositories.InvitationRepository,
			deps.Repositories.ApiKeyRepository,
		),
		Environment: NewEnvironmentDomainService(
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.FlagRepository,
			deps.Repositories.AccessRepository,
		),
		Flag: NewFlagDomainService(deps.Repositories.FlagRepository, deps.EvaluationEngine),
		Invitation: NewInvitationDomainService(
			deps.Repositories.InvitationRepository,
			deps.Repositories.ProjectRepository,
			deps.Repositories.UserRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.AccessRepository,
		),
		Member: NewMemberDomainService(
			deps.Repositories.AccessRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.PermissionRepository,
		),
		ApiKey: NewApiKeyDomainService(
			deps.Repositories.ApiKeyRepository,
			deps.Repositories.AccessRepository,
			deps.Repositories.PermissionRepository,
		),
		UserApiKey: NewUserApiKeyDomainService(deps.Repositories.UserApiKeyRepository),
	}
}
