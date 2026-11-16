package port

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type Services struct {
	HealthService                 HealthService
	EvaluatorService              EvaluatorService
	AuthService                   AuthService
	TotpService                   TotpService
	AccountService                AccountService
	AuthorizationService          AuthorizationService
	ProjectService                ProjectService
	EnvironmentService            EnvironmentService
	FlagService                   FlagService
	SdkService                    SdkService
	InvitationService             InvitationService
	MemberService                 MemberService
	PolicyService                 PolicyService
	RoleService                   RoleService
	ApiKeyService                 ApiKeyService
	UserApiKeyService             UserApiKeyService
	OAuthService                  OAuthService
	OrganizationService           OrganizationService
	OrganizationMemberService     OrganizationMemberService
	OrganizationInvitationService OrganizationInvitationService
	ContextAttributeService       ContextAttributeService
	RolloutStrategyService        RolloutStrategyService
	SegmentService                SegmentService
	ChangeRequestService          ChangeRequestService
	AuditService                  AuditService
}

type HealthService interface {
	Check(ctx context.Context) error
}

type EvaluatorService interface {
	Evaluate(ctx context.Context, query domain.EvaluateQuery) (bool, error)
}

type AuthService interface {
	SignIn(ctx context.Context, query domain.SignInQuery) (domain.SignInResult, error)
	SignUp(ctx context.Context, command domain.SignUpCommand) (domain.User, error)
	SignInWithGoogle(ctx context.Context, command domain.GoogleSignInCommand) (domain.SignInResult, error)
	SignInWithCode(ctx context.Context, command domain.SignInWithCodeCommand) (string, string, error)
	RefreshToken(ctx context.Context, query domain.RefreshTokenQuery) (string, string, error)
	VerifyAccessToken(ctx context.Context, query domain.VerifyAccessTokenQuery) (domain.User, error)
	VerifyApiKey(ctx context.Context, query domain.VerifyApiKeyQuery) (domain.AuthenticatedApiKey, error)
	VerifyUserApiKey(ctx context.Context, query domain.VerifyApiKeyQuery) (domain.User, domain.UserApiKey, error)
	VerifyOAuthToken(ctx context.Context, query domain.VerifyOAuthTokenQuery) (domain.User, domain.OAuthGrant, error)
	VerifyEmail(ctx context.Context, command domain.VerifyEmailCommand) (domain.User, error)
	ForgotPassword(ctx context.Context, command domain.ForgotPasswordCommand) error
	ResetPassword(ctx context.Context, command domain.ResetPasswordCommand) (domain.User, error)
	ChangePassword(ctx context.Context, command domain.ChangePasswordCommand) (string, string, error)
	SignOutAll(ctx context.Context, command domain.SignOutAllCommand) error
	UpdateProfile(ctx context.Context, command domain.UpdateProfileCommand) (domain.User, error)
}

type TotpService interface {
	GetTotpStatus(ctx context.Context, query domain.GetTotpStatusQuery) (domain.TotpStatus, error)
	StartTotpSetup(ctx context.Context, command domain.StartTotpSetupCommand) (domain.TotpSetup, error)
	EnableTotp(ctx context.Context, command domain.EnableTotpCommand) ([]string, error)
	DisableTotp(ctx context.Context, command domain.DisableTotpCommand) error
}

type AccountService interface {
	GetAccountDeletion(ctx context.Context, query domain.GetAccountDeletionQuery) ([]domain.OrganizationWithCounts, error)
	DeleteAccount(ctx context.Context, command domain.DeleteAccountCommand) error
}

type AuthorizationService interface {
	GetTarget(ctx context.Context, query domain.GetTargetQuery) (domain.Target, error)
	Authorize(ctx context.Context, query domain.AuthorizeQuery) error
	AuthorizeOrganization(ctx context.Context, query domain.AuthorizeOrganizationQuery) error
	ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.Access, error)
	ListActions(ctx context.Context) ([]domain.Action, error)
}

type ProjectService interface {
	CreateProject(ctx context.Context, command domain.CreateProjectCommand) (domain.Project, error)
	ListProjects(ctx context.Context, query domain.ListProjectsQuery) (domain.Page[domain.Project], error)
	ListOrganizationProjects(ctx context.Context, query domain.ListOrganizationProjectsQuery) (domain.Page[domain.Project], error)
	UpdateProject(ctx context.Context, command domain.UpdateProjectCommand) (domain.Project, error)
	DeleteProject(ctx context.Context, command domain.DeleteProjectCommand) error
}

type EnvironmentService interface {
	CreateEnvironment(ctx context.Context, command domain.CreateEnvironmentCommand) (domain.Environment, error)
	ListEnvironments(ctx context.Context, query domain.ListEnvironmentsQuery) (domain.Page[domain.Environment], error)
	UpdateEnvironment(ctx context.Context, command domain.UpdateEnvironmentCommand) (domain.Environment, error)
	SetEnvironmentProtection(ctx context.Context, command domain.SetEnvironmentProtectionCommand) (domain.Environment, error)
	DeleteEnvironment(ctx context.Context, command domain.DeleteEnvironmentCommand) error
}

type FlagService interface {
	CreateFlag(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error)
	ListFlags(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.FlagSummary], error)
	ListFlagTags(ctx context.Context, query domain.ListFlagTagsQuery) ([]string, error)
	GetFlag(ctx context.Context, query domain.GetFlagQuery) (domain.Flag, error)
	TestFlag(ctx context.Context, query domain.TestFlagQuery) (domain.FlagTest, error)
	UpdateFlag(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error)
	ListFlagVersions(ctx context.Context, query domain.ListFlagVersionsQuery) (domain.Page[domain.FlagVersionWithAuthor], error)
	RestoreFlagVersion(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, *domain.ChangeRequestWithActors, error)
	PatchFlag(ctx context.Context, command domain.PatchFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error)
	ArchiveFlags(ctx context.Context, command domain.ArchiveFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error)
	UnarchiveFlags(ctx context.Context, command domain.UnarchiveFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error)
	CompareFlags(ctx context.Context, query domain.CompareFlagsQuery) (domain.Page[domain.FlagComparison], error)
	PromoteFlags(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error)
	DeleteFlag(ctx context.Context, command domain.DeleteFlagCommand) (*domain.ChangeRequestWithActors, error)
}

type SdkService interface {
	GetSdkTokens(ctx context.Context, query domain.GetSdkTokensQuery) (domain.SdkTokens, error)
	GetSdkState(ctx context.Context, query domain.GetSdkStateQuery) (domain.SdkState, error)
}

type ChangeRequestService interface {
	ListChangeRequests(ctx context.Context, query domain.ListChangeRequestsQuery) (domain.Page[domain.ChangeRequestWithActors], error)
	GetChangeRequest(ctx context.Context, query domain.GetChangeRequestQuery) (domain.ChangeRequestWithActors, error)
	ApproveChangeRequest(ctx context.Context, command domain.ApproveChangeRequestCommand) (domain.ChangeRequestWithActors, error)
	CloseChangeRequest(ctx context.Context, command domain.CloseChangeRequestCommand) (domain.ChangeRequestWithActors, error)
}

type InvitationService interface {
	InviteMember(ctx context.Context, command domain.InviteMemberCommand) (domain.PendingInvitation, bool, error)
	ListInvitations(ctx context.Context, query domain.ListInvitationsQuery) (domain.Page[domain.PendingInvitation], error)
	ListInvitationRoles(ctx context.Context, query domain.ListInvitationRolesQuery) (domain.Page[domain.RoleWithPolicies], error)
	RevokeInvitation(ctx context.Context, command domain.RevokeInvitationCommand) error
	AcceptInvitation(ctx context.Context, command domain.AcceptInvitationCommand) (domain.Project, error)
}

type MemberService interface {
	ListMembers(ctx context.Context, query domain.ListMembersQuery) (domain.Page[domain.Member], error)
	SetMemberRoles(ctx context.Context, command domain.SetMemberRolesCommand) (domain.Member, error)
	SetMemberPolicy(ctx context.Context, command domain.SetMemberPolicyCommand) (domain.Member, error)
	RemoveMemberPolicy(ctx context.Context, command domain.RemoveMemberPolicyCommand) (domain.Member, error)
	RemoveMember(ctx context.Context, command domain.RemoveMemberCommand) error
	LeaveProject(ctx context.Context, command domain.LeaveProjectCommand) error
}

type PolicyService interface {
	ListPolicies(ctx context.Context, query domain.ListPoliciesQuery) (domain.Page[domain.Policy], error)
	CreatePolicy(ctx context.Context, command domain.CreatePolicyCommand) (domain.Policy, error)
	UpdatePolicy(ctx context.Context, command domain.UpdatePolicyCommand) (domain.Policy, error)
	DeletePolicy(ctx context.Context, command domain.DeletePolicyCommand) error
}

type RolloutStrategyService interface {
	ListRolloutStrategies(ctx context.Context, query domain.ListRolloutStrategiesQuery) (domain.Page[domain.RolloutStrategy], error)
	CreateRolloutStrategy(ctx context.Context, command domain.CreateRolloutStrategyCommand) (domain.RolloutStrategy, error)
	UpdateRolloutStrategy(ctx context.Context, command domain.UpdateRolloutStrategyCommand) (domain.RolloutStrategy, error)
	DeleteRolloutStrategy(ctx context.Context, command domain.DeleteRolloutStrategyCommand) error
}

type SegmentService interface {
	ListSegments(ctx context.Context, query domain.ListSegmentsQuery) (domain.Page[domain.Segment], error)
	CreateSegment(ctx context.Context, command domain.CreateSegmentCommand) (domain.Segment, error)
	UpdateSegment(ctx context.Context, command domain.UpdateSegmentCommand) (domain.Segment, *domain.ChangeRequestWithActors, error)
	DeleteSegment(ctx context.Context, command domain.DeleteSegmentCommand) error
	ListSegmentFlags(ctx context.Context, query domain.ListSegmentFlagsQuery) (domain.Page[domain.FlagRef], error)
}

type AuditService interface {
	ListProjectAuditEvents(ctx context.Context, query domain.ListProjectAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error)
	ListOrganizationAuditEvents(ctx context.Context, query domain.ListOrganizationAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error)
}

type ContextAttributeService interface {
	ListContextAttributes(ctx context.Context, query domain.ListContextAttributesQuery) (domain.Page[domain.ContextAttribute], error)
	CreateContextAttribute(ctx context.Context, command domain.CreateContextAttributeCommand) (domain.ContextAttribute, error)
	ImportContextAttributes(ctx context.Context, command domain.ImportContextAttributesCommand) (domain.ContextAttributeImport, error)
	UpdateContextAttribute(ctx context.Context, command domain.UpdateContextAttributeCommand) (domain.ContextAttribute, error)
	DeleteContextAttribute(ctx context.Context, command domain.DeleteContextAttributeCommand) error
	ListContextAttributeFlags(ctx context.Context, query domain.ListContextAttributeFlagsQuery) (domain.Page[domain.FlagRef], error)
	ListContextAttributeSegments(ctx context.Context, query domain.ListContextAttributeSegmentsQuery) (domain.Page[domain.Segment], error)
	CheckRules(ctx context.Context, query domain.CheckRulesQuery) ([]domain.RuleCheck, error)
}

type RoleService interface {
	ListRoles(ctx context.Context, query domain.ListRolesQuery) (domain.Page[domain.RoleWithPolicies], error)
	CreateRole(ctx context.Context, command domain.CreateRoleCommand) (domain.RoleWithPolicies, error)
	UpdateRole(ctx context.Context, command domain.UpdateRoleCommand) (domain.RoleWithPolicies, error)
	DeleteRole(ctx context.Context, command domain.DeleteRoleCommand) error
}

type ApiKeyService interface {
	CreateApiKey(ctx context.Context, command domain.CreateApiKeyCommand) (domain.ScopedApiKey, string, error)
	ListApiKeys(ctx context.Context, query domain.ListApiKeysQuery) (domain.Page[domain.ScopedApiKey], error)
	RevokeApiKey(ctx context.Context, command domain.RevokeApiKeyCommand) error
}

type UserApiKeyService interface {
	CreateUserApiKey(ctx context.Context, command domain.CreateUserApiKeyCommand) (domain.UserApiKey, string, error)
	ListUserApiKeys(ctx context.Context, query domain.ListUserApiKeysQuery) (domain.Page[domain.UserApiKey], error)
	RevokeUserApiKey(ctx context.Context, command domain.RevokeUserApiKeyCommand) error
}

type OAuthService interface {
	RegisterOAuthClient(ctx context.Context, command domain.RegisterOAuthClientCommand) (domain.OAuthClient, string, error)
	CheckOAuthAuthorization(ctx context.Context, query domain.CheckOAuthAuthorizationQuery) (domain.OAuthClient, error)
	AuthorizeOAuthClient(ctx context.Context, command domain.AuthorizeOAuthClientCommand) (string, error)
	ExchangeOAuthCode(ctx context.Context, command domain.ExchangeOAuthCodeCommand) (domain.OAuthTokens, error)
	RefreshOAuthTokens(ctx context.Context, command domain.RefreshOAuthTokensCommand) (domain.OAuthTokens, error)
	ListOAuthGrants(ctx context.Context, query domain.ListOAuthGrantsQuery) (domain.Page[domain.OAuthGrant], error)
	RevokeOAuthGrant(ctx context.Context, command domain.RevokeOAuthGrantCommand) error
}

type OrganizationService interface {
	CreateOrganization(ctx context.Context, command domain.CreateOrganizationCommand) (domain.Organization, error)
	ListOrganizations(ctx context.Context, query domain.ListOrganizationsQuery) (domain.Page[domain.OrganizationWithRole], error)
	GetOrganization(ctx context.Context, query domain.GetOrganizationQuery) (domain.Organization, error)
	UpdateOrganization(ctx context.Context, command domain.UpdateOrganizationCommand) (domain.Organization, error)
	DeleteOrganization(ctx context.Context, command domain.DeleteOrganizationCommand) error
}

type OrganizationMemberService interface {
	ListOrganizationMembers(ctx context.Context, query domain.ListOrganizationMembersQuery) (domain.Page[domain.OrganizationMemberWithUser], error)
	SetOrganizationMemberRole(ctx context.Context, command domain.SetOrganizationMemberRoleCommand) (domain.OrganizationMemberWithUser, error)
	RemoveOrganizationMember(ctx context.Context, command domain.RemoveOrganizationMemberCommand) error
	LeaveOrganization(ctx context.Context, command domain.LeaveOrganizationCommand) error
}

type OrganizationInvitationService interface {
	InviteOrganizationMember(ctx context.Context, command domain.InviteOrganizationMemberCommand) (domain.PendingOrganizationInvitation, bool, error)
	ListOrganizationInvitations(ctx context.Context, query domain.ListOrganizationInvitationsQuery) (domain.Page[domain.PendingOrganizationInvitation], error)
	RevokeOrganizationInvitation(ctx context.Context, command domain.RevokeOrganizationInvitationCommand) error
	AcceptOrganizationInvitation(ctx context.Context, command domain.AcceptOrganizationInvitationCommand) (domain.Organization, error)
}
