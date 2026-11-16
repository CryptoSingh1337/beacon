package application

import (
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type Dependencies struct {
	DomainServices   service.Services
	Database         port.Database
	Transactor       port.Transactor
	TokenIssuer      port.TokenIssuer
	IdentityVerifier port.IdentityVerifier
	Mailer           port.Mailer
	Tasks            port.TaskExecutor
	Distribution     port.DistributionPlane
}

func New(deps Dependencies) port.Services {
	flags := NewFlagApplicationService(deps.DomainServices.Flag, deps.DomainServices.ChangeRequest, deps.DomainServices.Audit, deps.Transactor, deps.Distribution)
	segments := NewSegmentApplicationService(deps.DomainServices.Segment, deps.DomainServices.ChangeRequest, deps.DomainServices.Audit, deps.Transactor)
	return port.Services{
		HealthService:    NewHealthApplicationService(deps.Database),
		EvaluatorService: NewEvaluatorApplicationService(deps.DomainServices.Evaluator),
		AuthService: NewAuthApplicationService(
			deps.DomainServices.Auth,
			deps.DomainServices.Totp,
			deps.DomainServices.Audit,
			deps.DomainServices.ApiKey,
			deps.DomainServices.UserApiKey,
			deps.DomainServices.OAuth,
			deps.Transactor,
			deps.TokenIssuer,
			deps.IdentityVerifier,
			deps.Mailer,
			deps.Tasks,
		),
		TotpService: NewTotpApplicationService(
			deps.DomainServices.Auth,
			deps.DomainServices.Totp,
			deps.Transactor,
			deps.Mailer,
		),
		AccountService: NewAccountApplicationService(
			deps.DomainServices.Auth,
			deps.DomainServices.Totp,
			deps.DomainServices.UserApiKey,
			deps.DomainServices.OAuth,
			deps.DomainServices.Organization,
			deps.DomainServices.OrganizationMember,
			deps.DomainServices.Project,
			deps.DomainServices.Audit,
			deps.Transactor,
			deps.Mailer,
		),
		AuthorizationService:          NewAuthorizationApplicationService(deps.DomainServices.Authorization),
		ProjectService:                NewProjectApplicationService(deps.DomainServices.Project, deps.DomainServices.OrganizationMember, deps.DomainServices.Audit, deps.Transactor),
		EnvironmentService:            NewEnvironmentApplicationService(deps.DomainServices.Environment, deps.DomainServices.Audit, deps.Transactor),
		FlagService:                   flags,
		SdkService:                    NewSdkApplicationService(deps.DomainServices.Flag, deps.Distribution),
		InvitationService:             NewInvitationApplicationService(deps.DomainServices.Invitation, deps.DomainServices.Audit, deps.Transactor, deps.Mailer),
		MemberService:                 NewMemberApplicationService(deps.DomainServices.Member, deps.DomainServices.Audit, deps.Transactor),
		PolicyService:                 NewPolicyApplicationService(deps.DomainServices.Policy, deps.DomainServices.Audit, deps.Transactor),
		RoleService:                   NewRoleApplicationService(deps.DomainServices.Role, deps.DomainServices.Audit, deps.Transactor),
		ApiKeyService:                 NewApiKeyApplicationService(deps.DomainServices.ApiKey, deps.DomainServices.Audit, deps.Transactor),
		UserApiKeyService:             NewUserApiKeyApplicationService(deps.DomainServices.UserApiKey),
		OAuthService:                  NewOAuthApplicationService(deps.DomainServices.OAuth),
		OrganizationService:           NewOrganizationApplicationService(deps.DomainServices.Organization, deps.DomainServices.Project, deps.DomainServices.Audit, deps.Transactor),
		OrganizationMemberService:     NewOrganizationMemberApplicationService(deps.DomainServices.OrganizationMember, deps.DomainServices.Audit, deps.Transactor),
		OrganizationInvitationService: NewOrganizationInvitationApplicationService(deps.DomainServices.OrganizationInvitation, deps.DomainServices.Audit, deps.Transactor, deps.Mailer),
		ContextAttributeService:       NewContextAttributeApplicationService(deps.DomainServices.ContextAttribute, deps.DomainServices.Audit, deps.Transactor),
		RolloutStrategyService:        NewRolloutStrategyApplicationService(deps.DomainServices.RolloutStrategy, deps.DomainServices.Audit, deps.Transactor),
		SegmentService:                segments,
		ChangeRequestService:          NewChangeRequestApplicationService(deps.DomainServices.ChangeRequest, flags, segments, deps.DomainServices.Audit, deps.Transactor),
		AuditService:                  NewAuditApplicationService(deps.DomainServices.Audit),
	}
}
