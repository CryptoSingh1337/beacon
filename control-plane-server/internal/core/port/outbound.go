package port

import (
	"context"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type Repositories struct {
	UserRepository         UserRepository
	UserIdentityRepository UserIdentityRepository
	UserMetadataRepository UserMetadataRepository
	ProjectRepository      ProjectRepository
	EnvironmentRepository  EnvironmentRepository
	FlagRepository         FlagRepository
	RoleRepository         RoleRepository
	PermissionRepository   PermissionRepository
	AccessRepository       AccessRepository
	InvitationRepository   InvitationRepository
	ApiKeyRepository       ApiKeyRepository
	UserApiKeyRepository   UserApiKeyRepository
}

type EvaluationEngine interface {
	Evaluate(ctx context.Context, rule string, data map[string]any) (bool, error)
	Validate(ctx context.Context, rule string) error
}

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	FindById(ctx context.Context, id uint64) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Update(ctx context.Context, user domain.User) (domain.User, error)
	UpdatePassword(ctx context.Context, user domain.User) (domain.User, error)
	IncrementVersion(ctx context.Context, id uint64) (domain.User, error)
}

type UserIdentityRepository interface {
	FindByProviderSubject(ctx context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error)
	Create(ctx context.Context, identity domain.UserIdentity) (domain.UserIdentity, error)
}

type UserMetadataRepository interface {
	FindByKey(ctx context.Context, userId uint64, key string) (domain.UserMetadata, error)
	Upsert(ctx context.Context, metadata domain.UserMetadata) (domain.UserMetadata, error)
	Increment(ctx context.Context, userId uint64, key string, now time.Time, resetBefore time.Time) (domain.UserMetadata, error)
}

type ProjectRepository interface {
	Create(ctx context.Context, project domain.Project) (domain.Project, error)
	FindById(ctx context.Context, id uint64) (domain.Project, error)
	FindByKey(ctx context.Context, key string) (domain.Project, error)
	FindByMember(ctx context.Context, userId uint64) ([]domain.Project, error)
	Update(ctx context.Context, project domain.Project) (domain.Project, error)
	Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Project, error)
}

type EnvironmentRepository interface {
	Create(ctx context.Context, environment domain.Environment) (domain.Environment, error)
	FindByProject(ctx context.Context, projectId uint64) ([]domain.Environment, error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.Environment, error)
	Update(ctx context.Context, environment domain.Environment) (domain.Environment, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Environment, error)
	DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error
}

type FlagRepository interface {
	Create(ctx context.Context, flag domain.Flag) (domain.Flag, error)
	FindByEnvironment(ctx context.Context, environmentId uint64) ([]domain.Flag, error)
	FindById(ctx context.Context, environmentId uint64, id uint64) (domain.Flag, error)
	Update(ctx context.Context, flag domain.Flag) (domain.Flag, error)
	Delete(ctx context.Context, environmentId uint64, id uint64, deletedBy uint64) (domain.Flag, error)
	DeleteByEnvironment(ctx context.Context, environmentId uint64, deletedBy uint64) error
	DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error
}

type RoleRepository interface {
	FindByName(ctx context.Context, name string) (domain.Role, error)
}

type PermissionRepository interface {
	FindAll(ctx context.Context) ([]domain.Permission, error)
}

type AccessRepository interface {
	FindGrants(ctx context.Context, userId uint64, projectId uint64, environmentId uint64) ([]domain.Grant, error)
	FindProjectGrants(ctx context.Context, userId uint64, projectId uint64) (map[uint64][]domain.Grant, error)
	FindRole(ctx context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64) (domain.UserSubjectRole, error)
	AssignRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error)
	UpdateRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error)
	SetRole(ctx context.Context, role domain.UserSubjectRole) (domain.UserSubjectRole, error)
	DeleteRole(ctx context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64, deletedBy uint64) error
	LockProjectOwners(ctx context.Context, projectId uint64) ([]domain.UserSubjectRole, error)
	FindMembers(ctx context.Context, projectId uint64) ([]domain.Member, error)
	FindMember(ctx context.Context, projectId uint64, userId uint64) (domain.Member, error)
	SetOverride(ctx context.Context, override domain.UserPermissionOverride) (domain.UserPermissionOverride, error)
	DeleteOverrides(ctx context.Context, userId uint64, subjectType domain.SubjectType, subjectId uint64, permissionIds []uint64, deletedBy uint64) error
	DeleteMemberAccess(ctx context.Context, projectId uint64, userId uint64, deletedBy uint64) error
	DeleteProjectAccess(ctx context.Context, projectId uint64, deletedBy uint64) error
	DeleteEnvironmentAccess(ctx context.Context, environmentId uint64, deletedBy uint64) error
}

type InvitationRepository interface {
	Create(ctx context.Context, invitation domain.Invitation) (domain.PendingInvitation, error)
	FindPendingByProject(ctx context.Context, projectId uint64) ([]domain.PendingInvitation, error)
	FindPendingByTokenHash(ctx context.Context, tokenHash string) (domain.Invitation, error)
	Accept(ctx context.Context, id uint64, acceptedBy uint64, acceptedAt time.Time) (domain.Invitation, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.Invitation, error)
	DeletePendingByEmail(ctx context.Context, projectId uint64, email string, deletedBy uint64) error
	DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error
}

type ApiKeyRepository interface {
	Create(ctx context.Context, apiKey domain.ApiKey) (domain.ApiKey, error)
	AddScope(ctx context.Context, scope domain.ApiKeyScope) (domain.ApiKeyScope, error)
	FindByProject(ctx context.Context, projectId uint64) ([]domain.ScopedApiKey, error)
	FindById(ctx context.Context, projectId uint64, id uint64) (domain.ScopedApiKey, error)
	Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ApiKey, error)
	DeleteByProject(ctx context.Context, projectId uint64, deletedBy uint64) error
}

type UserApiKeyRepository interface {
	Create(ctx context.Context, apiKey domain.UserApiKey) (domain.UserApiKey, error)
	FindByUser(ctx context.Context, userId uint64) ([]domain.UserApiKey, error)
	Delete(ctx context.Context, userId uint64, id uint64) (domain.UserApiKey, error)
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
	ParseVerificationToken(token string) (string, error)
	IssuePasswordResetToken(userId uint64, version uint64) (string, error)
	ParsePasswordResetToken(token string) (uint64, uint64, error)
}

type IdentityVerifier interface {
	Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error)
}

type Mailer interface {
	SendVerificationEmail(ctx context.Context, user domain.User, token string) error
	SendPasswordResetEmail(ctx context.Context, user domain.User, token string) error
	SendPasswordChangedEmail(ctx context.Context, user domain.User) error
	SendInvitationEmail(ctx context.Context, invitation domain.PendingInvitation, token string) error
}
