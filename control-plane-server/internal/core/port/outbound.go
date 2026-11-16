package port

import (
	"context"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/shared/executor"
)

type Repositories struct {
	UserRepository                   UserRepository
	UserIdentityRepository           UserIdentityRepository
	UserMetadataRepository           UserMetadataRepository
	UserTotpRepository               UserTotpRepository
	UserRecoveryCodeRepository       UserRecoveryCodeRepository
	ProjectRepository                ProjectRepository
	EnvironmentRepository            EnvironmentRepository
	FlagRepository                   FlagRepository
	FlagVersionRepository            FlagVersionRepository
	ActionRepository                 ActionRepository
	PolicyRepository                 PolicyRepository
	RoleRepository                   RoleRepository
	AccessRepository                 AccessRepository
	InvitationRepository             InvitationRepository
	ApiKeyRepository                 ApiKeyRepository
	UserApiKeyRepository             UserApiKeyRepository
	OAuthClientRepository            OAuthClientRepository
	OAuthCodeRepository              OAuthCodeRepository
	OAuthGrantRepository             OAuthGrantRepository
	OrganizationRepository           OrganizationRepository
	OrganizationInvitationRepository OrganizationInvitationRepository
	ContextAttributeRepository       ContextAttributeRepository
	RolloutStrategyRepository        RolloutStrategyRepository
	SegmentRepository                SegmentRepository
	ChangeRequestRepository          ChangeRequestRepository
	AuditEventRepository             AuditEventRepository
}

type EvaluationEngine interface {
	Inspect(ctx context.Context, rule string) (domain.RuleInspection, error)
	Evaluate(ctx context.Context, input domain.EvaluationInput) domain.RuleEvaluation
}

type Database interface {
	Ping(ctx context.Context) error
}

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
	WithinOrganizationTx(ctx context.Context, organizationId uint64, fn func(ctx context.Context) error) error
	WithinProjectTx(ctx context.Context, projectId uint64, fn func(ctx context.Context) error) error
	LockUser(ctx context.Context, userId uint64) error
	LockOrganization(ctx context.Context, organizationId uint64) error
	LockProject(ctx context.Context, projectId uint64) error
	LockOrganizationProjects(ctx context.Context, organizationId uint64) ([]uint64, error)
}

type UserRepository interface {
	FindById(ctx context.Context, id uint64) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	MarkEmailVerified(ctx context.Context, id uint64, verifiedAt time.Time) (domain.User, error)
	UpdatePassword(ctx context.Context, user domain.User) (domain.User, error)
	UpdateProfile(ctx context.Context, user domain.User) (domain.User, error)
	IncrementVersion(ctx context.Context, id uint64) (domain.User, error)
	Delete(ctx context.Context, id uint64) (domain.User, error)
}

type UserIdentityRepository interface {
	FindByProviderSubject(ctx context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error)
	Create(ctx context.Context, identity domain.UserIdentity) (domain.UserIdentity, error)
	DeleteByUser(ctx context.Context, userId uint64) error
}

type UserMetadataRepository interface {
	FindByKey(ctx context.Context, userId uint64, key string) (domain.UserMetadata, error)
	Upsert(ctx context.Context, metadata domain.UserMetadata) (domain.UserMetadata, error)
	UpsertIfUpdatedBefore(ctx context.Context, metadata domain.UserMetadata, before time.Time) (domain.UserMetadata, error)
	Increment(ctx context.Context, userId uint64, key string, now time.Time, resetBefore time.Time, limit int) (domain.UserMetadata, error)
}

type UserTotpRepository interface {
	FindByUser(ctx context.Context, userId uint64) (domain.UserTotp, error)
	UpsertPending(ctx context.Context, totp domain.UserTotp) (domain.UserTotp, error)
	Enable(ctx context.Context, id uint64, secret string, enabledAt time.Time, step uint64) (domain.UserTotp, error)
	UseStep(ctx context.Context, id uint64, step uint64) (domain.UserTotp, error)
	Delete(ctx context.Context, userId uint64) error
}

type UserRecoveryCodeRepository interface {
	Replace(ctx context.Context, userId uint64, codeHashes []string, createdAt time.Time) error
	Use(ctx context.Context, userId uint64, codeHash string, usedAt time.Time) error
	CountUnused(ctx context.Context, userId uint64) (int, error)
	DeleteByUser(ctx context.Context, userId uint64) error
}

type ProjectRepository interface {
	Create(ctx context.Context, project domain.Project) (domain.Project, error)
	FindById(ctx context.Context, id uint64) (domain.Project, error)
	FindByKey(ctx context.Context, key string) (domain.Project, error)
	FindByIds(ctx context.Context, ids []uint64) ([]domain.Project, error)
	Update(ctx context.Context, project domain.Project) (domain.Project, error)
	Delete(ctx context.Context, ids []uint64, deletedBy uint64) ([]domain.Project, error)
}

type EnvironmentRepository interface {
	Create(ctx context.Context, environment domain.Environment) (domain.Environment, error)
	FindByProject(ctx context.Context, projectId uint64) ([]domain.Environment, error)
	FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Environment], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.Environment, error)
	Update(ctx context.Context, environment domain.Environment) (domain.Environment, error)
	SetProtected(ctx context.Context, projectId uint64, id uint64, protected bool, updatedBy uint64) (domain.Environment, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Environment, error)
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type ChangeRequestRepository interface {
	Create(ctx context.Context, request domain.ChangeRequest) (domain.ChangeRequest, error)
	FindPageByProject(ctx context.Context, projectId uint64, filter domain.ChangeRequestFilter, page domain.PageRequest) (domain.Page[domain.ChangeRequestWithActors], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.ChangeRequestWithActors, error)
	FindPending(ctx context.Context, projectId uint64, environmentId *uint64) ([]domain.ChangeRequest, error)
	SetStatus(ctx context.Context, projectId uint64, id uint64, status domain.ChangeRequestStatus, updatedBy uint64) error
	DeleteByEnvironment(ctx context.Context, projectId uint64, environmentId uint64, deletedBy uint64) error
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type FlagRepository interface {
	Create(ctx context.Context, flag domain.Flag) (domain.Flag, error)
	CreateMany(ctx context.Context, flags []domain.Flag) ([]domain.Flag, error)
	FindByEnvironment(ctx context.Context, environmentId uint64, filter domain.FlagFilter, page domain.PageRequest) (domain.Page[domain.FlagSummary], error)
	FindTags(ctx context.Context, environmentId uint64) ([]string, error)
	FindById(ctx context.Context, environmentId uint64, id uint64) (domain.Flag, error)
	FindByKeys(ctx context.Context, environmentId uint64, keys []string) ([]domain.Flag, error)
	FindComparison(ctx context.Context, sourceEnvironmentId uint64, targetEnvironmentId uint64, differs bool, now time.Time, page domain.PageRequest) (domain.Page[domain.Flag], error)
	FindByAttribute(ctx context.Context, environmentIds []uint64, path string, segmentKeys []string, page domain.PageRequest) (domain.Page[domain.FlagRef], error)
	FindBySegment(ctx context.Context, environmentIds []uint64, key string, page domain.PageRequest) (domain.Page[domain.FlagRef], error)
	FindEnvironmentIdsBySegment(ctx context.Context, environmentIds []uint64, key string) ([]uint64, error)
	FindByIds(ctx context.Context, environmentId uint64, ids []uint64) ([]domain.Flag, error)
	FindActiveByEnvironment(ctx context.Context, environmentId uint64) ([]domain.Flag, error)
	Update(ctx context.Context, flag domain.Flag) (domain.Flag, error)
	UpdatePromoted(ctx context.Context, flags []domain.Flag) ([]domain.Flag, error)
	Patch(ctx context.Context, environmentId uint64, id uint64, patch domain.FlagPatch, updatedBy uint64) (domain.Flag, error)
	Archive(ctx context.Context, environmentId uint64, ids []uint64, archivedBy uint64) ([]domain.Flag, error)
	Unarchive(ctx context.Context, environmentId uint64, ids []uint64, unarchivedBy uint64) ([]domain.Flag, error)
	Delete(ctx context.Context, environmentId uint64, id uint64, deletedBy uint64) (domain.Flag, error)
	DeleteByEnvironment(ctx context.Context, environmentId uint64, deletedBy uint64) error
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type FlagVersionRepository interface {
	Create(ctx context.Context, versions []domain.FlagVersion) error
	FindByFlag(ctx context.Context, flagId uint64, page domain.PageRequest) (domain.Page[domain.FlagVersionWithAuthor], error)
	FindByVersion(ctx context.Context, flagId uint64, version uint64) (domain.FlagVersion, error)
}

type ContextAttributeRepository interface {
	Create(ctx context.Context, attribute domain.ContextAttribute) (domain.ContextAttribute, error)
	CreateMany(ctx context.Context, attributes []domain.ContextAttribute) ([]domain.ContextAttribute, error)
	FindByProject(ctx context.Context, projectId uint64) ([]domain.ContextAttribute, error)
	FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.ContextAttribute], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.ContextAttribute, error)
	FindByPath(ctx context.Context, projectId uint64, path string) (domain.ContextAttribute, error)
	Update(ctx context.Context, attribute domain.ContextAttribute) (domain.ContextAttribute, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ContextAttribute, error)
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type RolloutStrategyRepository interface {
	Create(ctx context.Context, strategy domain.RolloutStrategy) (domain.RolloutStrategy, error)
	FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.RolloutStrategy], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.RolloutStrategy, error)
	Update(ctx context.Context, strategy domain.RolloutStrategy) (domain.RolloutStrategy, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.RolloutStrategy, error)
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type SegmentRepository interface {
	Create(ctx context.Context, segment domain.Segment) (domain.Segment, error)
	FindPageByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Segment], error)
	FindByAttributeText(ctx context.Context, projectId uint64, text string, page domain.PageRequest) (domain.Page[domain.Segment], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.Segment, error)
	FindByKeys(ctx context.Context, projectId uint64, keys []string) ([]domain.Segment, error)
	Update(ctx context.Context, segment domain.Segment) (domain.Segment, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Segment, error)
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type AuditEventRepository interface {
	Create(ctx context.Context, events []domain.AuditEvent) error
	FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error)
	FindByOrganization(ctx context.Context, organizationId uint64, page domain.PageRequest) (domain.Page[domain.AuditEventWithActor], error)
}

type ActionRepository interface {
	FindAll(ctx context.Context) ([]domain.Action, error)
}

type PolicyRepository interface {
	FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Policy], error)
	FindByName(ctx context.Context, projectId uint64, name string) (domain.Policy, error)
	FindByIds(ctx context.Context, projectId uint64, ids []uint64) ([]domain.Policy, error)
	IsInUse(ctx context.Context, id uint64) (bool, error)
	Create(ctx context.Context, policy domain.Policy) (domain.Policy, error)
	Update(ctx context.Context, policy domain.Policy) (domain.Policy, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) error
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type RoleRepository interface {
	FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.RoleWithPolicies], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.RoleWithPolicies, error)
	FindByName(ctx context.Context, projectId uint64, name string) (domain.Role, error)
	FindByIds(ctx context.Context, projectId uint64, ids []uint64) ([]domain.Role, error)
	IsInUse(ctx context.Context, id uint64, now time.Time) (bool, error)
	Create(ctx context.Context, role domain.Role) (domain.Role, error)
	Update(ctx context.Context, role domain.Role) (domain.Role, error)
	SetPolicies(ctx context.Context, roleId uint64, policyIds []uint64, setBy uint64, setAt time.Time) error
	Delete(ctx context.Context, id uint64, deletedBy uint64) error
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type AccessRepository interface {
	FindAccess(ctx context.Context, userId uint64) ([]domain.Access, error)
	FindAccessPage(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.Access], error)
	FindProjectAccess(ctx context.Context, userId uint64, projectId uint64) (domain.Access, error)
	FindTarget(ctx context.Context, userId uint64, projectKey string, environmentId uint64, environmentKey string) (domain.Target, error)
	FindProjectTarget(ctx context.Context, projectKey string, environmentId uint64, environmentKey string) (domain.Target, error)
	FindOrganizationAccess(ctx context.Context, userId uint64, organizationId uint64, page domain.PageRequest) (domain.Page[domain.Access], error)
	FindMembers(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.Member], error)
	FindMember(ctx context.Context, projectId uint64, userId uint64) (domain.Member, error)
	FindProjectMember(ctx context.Context, projectId uint64, userId uint64) (domain.ProjectMember, error)
	CreateMember(ctx context.Context, member domain.ProjectMember) (domain.ProjectMember, error)
	SetMemberRoles(ctx context.Context, memberId uint64, roleIds []uint64, setBy uint64, setAt time.Time) error
	BumpMemberVersion(ctx context.Context, projectId uint64, userId uint64, version uint64, updatedBy uint64) (domain.ProjectMember, error)
	SetMemberPolicy(ctx context.Context, projectId uint64, userId uint64, version uint64, policy domain.PolicyDocument, updatedBy uint64) (domain.ProjectMember, error)
	RemoveMemberPolicy(ctx context.Context, projectId uint64, userId uint64, version uint64, updatedBy uint64) (domain.ProjectMember, error)
	FindProjectOwners(ctx context.Context, projectId uint64) ([]domain.ProjectMember, error)
	DeleteMember(ctx context.Context, projectId uint64, userId uint64, version uint64, deletedBy uint64) error
	DeleteProjectMembers(ctx context.Context, projectIds []uint64, deletedBy uint64) error
	DeleteMembershipsInOrganization(ctx context.Context, organizationId uint64, userId uint64, deletedBy uint64) ([]uint64, error)
}

type InvitationRepository interface {
	Create(ctx context.Context, invitation domain.Invitation) (domain.PendingInvitation, error)
	FindPendingByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.PendingInvitation], error)
	FindPendingByTokenHash(ctx context.Context, tokenHash string) (domain.Invitation, error)
	CountSentBy(ctx context.Context, userId uint64, since time.Time) (int, error)
	CountSentTo(ctx context.Context, email string, since time.Time) (int, error)
	Accept(ctx context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.Invitation, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Invitation, error)
	DeletePendingByEmail(ctx context.Context, projectId uint64, email string, deletedBy uint64) ([]uint64, error)
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type OrganizationRepository interface {
	Create(ctx context.Context, organization domain.Organization) (domain.Organization, error)
	FindById(ctx context.Context, id uint64) (domain.Organization, error)
	FindByKey(ctx context.Context, key string) (domain.Organization, error)
	FindByUser(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.OrganizationWithRole], error)
	FindSoleOwnedByUser(ctx context.Context, userId uint64) ([]domain.OrganizationWithCounts, error)
	Update(ctx context.Context, organization domain.Organization) (domain.Organization, error)
	Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Organization, error)
	CreateMember(ctx context.Context, member domain.OrganizationMember) error
	CreateMemberIfAbsent(ctx context.Context, member domain.OrganizationMember) (bool, error)
	FindMember(ctx context.Context, organizationId uint64, userId uint64) (domain.OrganizationMember, error)
	FindMemberWithUser(ctx context.Context, organizationId uint64, userId uint64) (domain.OrganizationMemberWithUser, error)
	FindMembers(ctx context.Context, organizationId uint64, page domain.PageRequest) (domain.Page[domain.OrganizationMemberWithUser], error)
	FindMembershipsByUser(ctx context.Context, userId uint64) ([]domain.OrganizationMember, error)
	FindOwners(ctx context.Context, organizationId uint64) ([]domain.OrganizationMember, error)
	SetMemberRole(ctx context.Context, organizationId uint64, userId uint64, current domain.OrganizationRole, role domain.OrganizationRole, updatedBy uint64) (domain.OrganizationMemberWithUser, error)
	DeleteMember(ctx context.Context, organizationId uint64, userId uint64, role domain.OrganizationRole, deletedBy uint64) (domain.OrganizationMemberWithUser, error)
	DeleteMembers(ctx context.Context, organizationId uint64, deletedBy uint64) error
}

type OrganizationInvitationRepository interface {
	Create(ctx context.Context, invitation domain.OrganizationInvitation) (domain.PendingOrganizationInvitation, error)
	FindPendingByOrganization(ctx context.Context, organizationId uint64, page domain.PageRequest) (domain.Page[domain.PendingOrganizationInvitation], error)
	FindPendingByTokenHash(ctx context.Context, tokenHash string) (domain.OrganizationInvitation, error)
	CountSentBy(ctx context.Context, userId uint64, since time.Time) (int, error)
	CountSentTo(ctx context.Context, email string, since time.Time) (int, error)
	Accept(ctx context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.OrganizationInvitation, error)
	Delete(ctx context.Context, organizationId uint64, id uint64, deletedBy uint64) (domain.OrganizationInvitation, error)
	DeletePendingByEmail(ctx context.Context, organizationId uint64, email string, deletedBy uint64) ([]uint64, error)
	DeleteByOrganization(ctx context.Context, organizationId uint64, deletedBy uint64) error
}

type ApiKeyRepository interface {
	Create(ctx context.Context, apiKey domain.ApiKey) (domain.ApiKey, error)
	AddScopes(ctx context.Context, apiKeyId uint64, actionIds []uint64, createdBy uint64, createdAt time.Time) error
	FindByProject(ctx context.Context, projectId uint64, page domain.PageRequest) (domain.Page[domain.ScopedApiKey], error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.ScopedApiKey, error)
	FindByHash(ctx context.Context, keyHash string) (domain.AuthenticatedApiKey, error)
	MarkUsed(ctx context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ApiKey, error)
	DeleteByProjects(ctx context.Context, projectIds []uint64, deletedBy uint64) error
}

type UserApiKeyRepository interface {
	Create(ctx context.Context, apiKey domain.UserApiKey) (domain.UserApiKey, error)
	FindByUser(ctx context.Context, userId uint64, page domain.PageRequest) (domain.Page[domain.UserApiKey], error)
	FindByHash(ctx context.Context, keyHash string) (domain.UserApiKey, error)
	MarkUsed(ctx context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error
	Delete(ctx context.Context, userId uint64, id uint64) (domain.UserApiKey, error)
	DeleteByUser(ctx context.Context, userId uint64) error
}

type OAuthClientRepository interface {
	Create(ctx context.Context, client domain.OAuthClient) (domain.OAuthClient, error)
	FindByKey(ctx context.Context, key string) (domain.OAuthClient, error)
}

type OAuthCodeRepository interface {
	Create(ctx context.Context, code domain.OAuthCode) (domain.OAuthCode, error)
	Use(ctx context.Context, codeHash string, usedAt time.Time) (domain.OAuthCode, error)
}

type OAuthGrantRepository interface {
	Create(ctx context.Context, grant domain.OAuthGrant) (domain.OAuthGrant, error)
	FindByAccessTokenHash(ctx context.Context, accessTokenHash string) (domain.OAuthGrant, error)
	FindByRefreshTokenHash(ctx context.Context, refreshTokenHash string) (domain.OAuthGrant, error)
	Rotate(ctx context.Context, grant domain.OAuthGrant, previousRefreshTokenHash string, usedAt time.Time) (domain.OAuthGrant, error)
	RevokeByUsedRefreshToken(ctx context.Context, refreshTokenHash string, oauthClientId uint64, usedBefore time.Time) (domain.OAuthGrant, error)
	FindByUser(ctx context.Context, userId uint64, now time.Time, page domain.PageRequest) (domain.Page[domain.OAuthGrant], error)
	MarkUsed(ctx context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error
	Delete(ctx context.Context, userId uint64, id uint64) (domain.OAuthGrant, error)
	DeleteByUser(ctx context.Context, userId uint64) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type TokenIssuer interface {
	Issue(userId uint64, version uint64) (string, string, error)
	ParseAccessToken(token string) (uint64, uint64, error)
	ParseRefreshToken(token string) (uint64, uint64, error)
	IssueVerificationToken(email string) (string, time.Time, error)
	VerificationTokenLifetime() time.Duration
	ParseVerificationToken(token string) (string, error)
	IssuePasswordResetToken(userId uint64, version uint64) (string, error)
	ParsePasswordResetToken(token string) (uint64, uint64, error)
	IssueMfaToken(userId uint64, version uint64) (string, error)
	ParseMfaToken(token string) (uint64, uint64, error)
}

type OtpGenerator interface {
	Generate(accountName string) (domain.TotpSetup, error)
	Validate(secret string, code string, at time.Time) (uint64, bool)
}

type SecretCipher interface {
	Seal(plaintext string) string
	Open(sealed string) (string, error)
}

type IdentityVerifier interface {
	Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error)
}

type Mailer interface {
	SendVerificationEmail(ctx context.Context, user domain.User, token string) error
	SendPasswordResetEmail(ctx context.Context, user domain.User, token string) error
	SendPasswordChangedEmail(ctx context.Context, user domain.User) error
	SendTotpEnabledEmail(ctx context.Context, user domain.User) error
	SendTotpDisabledEmail(ctx context.Context, user domain.User) error
	SendAccountDeletedEmail(ctx context.Context, user domain.User) error
	SendInvitationEmail(ctx context.Context, invitation domain.PendingInvitation, token string) error
	SendOrganizationInvitationEmail(ctx context.Context, invitation domain.PendingOrganizationInvitation, token string) error
}

type TaskExecutor interface {
	Submit(ctx context.Context, task executor.Task) error
}

type DistributionPlane interface {
	PublishFlag(ctx context.Context, projectKey string, environmentKey string, flag domain.Flag) error
	IssueTokens(subject string, projectKey string, environmentKey string) (domain.SdkTokens, error)
	StreamPosition(ctx context.Context, projectKey string, environmentKey string) (domain.StreamPosition, error)
}
