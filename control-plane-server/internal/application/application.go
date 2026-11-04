package application

import (
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type Dependencies struct {
	DomainServices   service.Services
	Transactor       port.Transactor
	TokenIssuer      port.TokenIssuer
	IdentityVerifier port.IdentityVerifier
	Mailer           port.Mailer
}

func New(deps Dependencies) port.Services {
	return port.Services{
		EvaluatorService: NewEvaluatorApplicationService(deps.DomainServices.Evaluator),
		AuthService: NewAuthApplicationService(
			deps.DomainServices.Auth,
			deps.DomainServices.Totp,
			deps.Transactor,
			deps.TokenIssuer,
			deps.IdentityVerifier,
			deps.Mailer,
		),
		TotpService: NewTotpApplicationService(
			deps.DomainServices.Auth,
			deps.DomainServices.Totp,
			deps.Transactor,
			deps.Mailer,
		),
		AuthorizationService:          NewAuthorizationApplicationService(deps.DomainServices.Authorization),
		ProjectService:                NewProjectApplicationService(deps.DomainServices.Project, deps.Transactor),
		EnvironmentService:            NewEnvironmentApplicationService(deps.DomainServices.Environment, deps.Transactor),
		FlagService:                   NewFlagApplicationService(deps.DomainServices.Flag, deps.Transactor),
		InvitationService:             NewInvitationApplicationService(deps.DomainServices.Invitation, deps.Transactor, deps.Mailer),
		MemberService:                 NewMemberApplicationService(deps.DomainServices.Member, deps.Transactor),
		PolicyService:                 NewPolicyApplicationService(deps.DomainServices.Policy, deps.Transactor),
		RoleService:                   NewRoleApplicationService(deps.DomainServices.Role, deps.Transactor),
		ApiKeyService:                 NewApiKeyApplicationService(deps.DomainServices.ApiKey, deps.Transactor),
		UserApiKeyService:             NewUserApiKeyApplicationService(deps.DomainServices.UserApiKey),
		OrganizationService:           NewOrganizationApplicationService(deps.DomainServices.Organization, deps.DomainServices.Project, deps.Transactor),
		OrganizationMemberService:     NewOrganizationMemberApplicationService(deps.DomainServices.OrganizationMember, deps.Transactor),
		OrganizationInvitationService: NewOrganizationInvitationApplicationService(deps.DomainServices.OrganizationInvitation, deps.Transactor, deps.Mailer),
		ContextAttributeService:       NewContextAttributeApplicationService(deps.DomainServices.ContextAttribute, deps.Transactor),
		RolloutStrategyService:        NewRolloutStrategyApplicationService(deps.DomainServices.RolloutStrategy),
	}
}
