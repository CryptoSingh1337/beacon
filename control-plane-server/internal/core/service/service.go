package service

import "github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"

type Dependencies struct {
	Repositories     port.Repositories
	EvaluationEngine port.EvaluationEngine
	PasswordHasher   port.PasswordHasher
	OtpGenerator     port.OtpGenerator
	SecretCipher     port.SecretCipher
}

type Services struct {
	Evaluator              *EvaluatorDomainService
	Auth                   *AuthDomainService
	Totp                   *TotpDomainService
	Authorization          *AuthorizationDomainService
	Project                *ProjectDomainService
	Environment            *EnvironmentDomainService
	Flag                   *FlagDomainService
	Invitation             *InvitationDomainService
	Member                 *MemberDomainService
	Policy                 *PolicyDomainService
	Role                   *RoleDomainService
	ApiKey                 *ApiKeyDomainService
	UserApiKey             *UserApiKeyDomainService
	OAuth                  *OAuthDomainService
	Organization           *OrganizationDomainService
	OrganizationMember     *OrganizationMemberDomainService
	OrganizationInvitation *OrganizationInvitationDomainService
	ContextAttribute       *ContextAttributeDomainService
	RolloutStrategy        *RolloutStrategyDomainService
	Segment                *SegmentDomainService
	Audit                  *AuditDomainService
}

func New(deps Dependencies) Services {
	return Services{
		Evaluator: NewEvaluatorDomainService(deps.EvaluationEngine),
		Auth: NewAuthDomainService(
			deps.Repositories.UserRepository,
			deps.Repositories.UserIdentityRepository,
			deps.Repositories.UserMetadataRepository,
			deps.Repositories.OrganizationRepository,
			deps.PasswordHasher,
		),
		Totp: NewTotpDomainService(
			deps.Repositories.UserTotpRepository,
			deps.Repositories.UserRecoveryCodeRepository,
			deps.Repositories.UserMetadataRepository,
			deps.OtpGenerator,
			deps.SecretCipher,
		),
		Authorization: NewAuthorizationDomainService(
			deps.Repositories.AccessRepository,
			deps.Repositories.ActionRepository,
			deps.Repositories.OrganizationRepository,
		),
		Project: NewProjectDomainService(
			deps.Repositories.ProjectRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.FlagRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.PolicyRepository,
			deps.Repositories.AccessRepository,
			deps.Repositories.InvitationRepository,
			deps.Repositories.ApiKeyRepository,
			deps.Repositories.ContextAttributeRepository,
			deps.Repositories.RolloutStrategyRepository,
			deps.Repositories.SegmentRepository,
		),
		Environment: NewEnvironmentDomainService(
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.FlagRepository,
		),
		Flag: NewFlagDomainService(
			deps.Repositories.FlagRepository,
			deps.Repositories.FlagVersionRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.ContextAttributeRepository,
			deps.Repositories.SegmentRepository,
			deps.EvaluationEngine,
		),
		Invitation: NewInvitationDomainService(
			deps.Repositories.InvitationRepository,
			deps.Repositories.ProjectRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.UserRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.PolicyRepository,
			deps.Repositories.AccessRepository,
			deps.Repositories.OrganizationRepository,
		),
		Member: NewMemberDomainService(
			deps.Repositories.AccessRepository,
			deps.Repositories.RoleRepository,
			deps.Repositories.ProjectRepository,
		),
		Policy: NewPolicyDomainService(deps.Repositories.PolicyRepository),
		Role: NewRoleDomainService(
			deps.Repositories.RoleRepository,
			deps.Repositories.PolicyRepository,
		),
		ApiKey: NewApiKeyDomainService(
			deps.Repositories.ApiKeyRepository,
			deps.Repositories.ActionRepository,
			deps.Repositories.EnvironmentRepository,
		),
		UserApiKey: NewUserApiKeyDomainService(deps.Repositories.UserApiKeyRepository),
		OAuth: NewOAuthDomainService(
			deps.Repositories.OAuthClientRepository,
			deps.Repositories.OAuthCodeRepository,
			deps.Repositories.OAuthGrantRepository,
		),
		Organization: NewOrganizationDomainService(
			deps.Repositories.OrganizationRepository,
			deps.Repositories.OrganizationInvitationRepository,
		),
		OrganizationMember: NewOrganizationMemberDomainService(
			deps.Repositories.OrganizationRepository,
			deps.Repositories.AccessRepository,
		),
		OrganizationInvitation: NewOrganizationInvitationDomainService(
			deps.Repositories.OrganizationInvitationRepository,
			deps.Repositories.OrganizationRepository,
			deps.Repositories.UserRepository,
		),
		ContextAttribute: NewContextAttributeDomainService(
			deps.Repositories.ContextAttributeRepository,
			deps.Repositories.ProjectRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.FlagRepository,
			deps.Repositories.SegmentRepository,
			deps.EvaluationEngine,
		),
		RolloutStrategy: NewRolloutStrategyDomainService(
			deps.Repositories.RolloutStrategyRepository,
			deps.Repositories.ContextAttributeRepository,
		),
		Segment: NewSegmentDomainService(
			deps.Repositories.SegmentRepository,
			deps.Repositories.EnvironmentRepository,
			deps.Repositories.FlagRepository,
			deps.EvaluationEngine,
		),
		Audit: NewAuditDomainService(deps.Repositories.AuditEventRepository),
	}
}
