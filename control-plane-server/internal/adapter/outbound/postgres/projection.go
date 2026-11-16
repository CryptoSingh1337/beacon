package postgres

import (
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type AccessProjection struct {
	ProjectId  uint64                 `db:"project_id"`
	ProjectKey string                 `db:"project_key"`
	Owner      bool                   `db:"owner"`
	Roles      []string               `db:"roles"`
	Documents  []PolicyDocumentEntity `db:"documents"`
	Policy     *PolicyDocumentEntity  `db:"policy"`
}

type TargetProjection struct {
	AccessProjection
	ProjectName            string     `db:"project_name"`
	ProjectDescription     *string    `db:"project_description"`
	OrganizationId         uint64     `db:"organization_id"`
	ProjectCreatedBy       uint64     `db:"project_created_by"`
	ProjectUpdatedBy       *uint64    `db:"project_updated_by"`
	ProjectCreatedAt       time.Time  `db:"project_created_at"`
	ProjectUpdatedAt       *time.Time `db:"project_updated_at"`
	EnvironmentId          *uint64    `db:"environment_id"`
	EnvironmentKey         *string    `db:"environment_key"`
	EnvironmentName        *string    `db:"environment_name"`
	EnvironmentDescription *string    `db:"environment_description"`
	EnvironmentProtected   *bool      `db:"environment_protected"`
	EnvironmentVersion     *uint64    `db:"environment_version"`
	EnvironmentCreatedBy   *uint64    `db:"environment_created_by"`
	EnvironmentUpdatedBy   *uint64    `db:"environment_updated_by"`
	EnvironmentCreatedAt   *time.Time `db:"environment_created_at"`
	EnvironmentUpdatedAt   *time.Time `db:"environment_updated_at"`
}

type InUseProjection struct {
	InUse bool `db:"in_use"`
}

type IdProjection struct {
	Id uint64 `db:"id"`
}

type CountProjection struct {
	Count int `db:"count"`
}

type FlagTagProjection struct {
	Tag string `db:"tag"`
}

type FlagSummaryProjection struct {
	Id            uint64             `db:"id"`
	EnvironmentId uint64             `db:"environment_id"`
	Key           string             `db:"key"`
	Name          string             `db:"name"`
	Description   *string            `db:"description"`
	Type          domain.FlagType    `db:"type"`
	Enabled       bool               `db:"enabled"`
	Tags          []string           `db:"tags"`
	Temporary     bool               `db:"temporary"`
	Rollout       *FlagRolloutEntity `db:"rollout"`
	StartsAt      time.Time          `db:"starts_at"`
	EndsAt        *time.Time         `db:"ends_at"`
	ArchivedAt    *time.Time         `db:"archived_at"`
}

type FlagRefProjection struct {
	Id             uint64 `db:"id"`
	Key            string `db:"key"`
	Name           string `db:"name"`
	EnvironmentId  uint64 `db:"environment_id"`
	EnvironmentKey string `db:"environment_key"`
}

type PendingInvitationProjection struct {
	Id             uint64    `db:"id"`
	ProjectId      uint64    `db:"project_id"`
	Project        string    `db:"project"`
	Email          string    `db:"email"`
	RoleId         uint64    `db:"role_id"`
	Role           string    `db:"role"`
	InvitedBy      string    `db:"invited_by"`
	InvitedByEmail string    `db:"invited_by_email"`
	ExpiresAt      time.Time `db:"expires_at"`
	CreatedAt      time.Time `db:"created_at"`
}

type MemberProjection struct {
	MemberId uint64                `db:"member_id"`
	UserId   uint64                `db:"user_id"`
	Name     string                `db:"name"`
	Email    string                `db:"email"`
	Image    string                `db:"image"`
	Roles    []NamedRefProjection  `db:"roles"`
	Policy   *PolicyDocumentEntity `db:"policy"`
	Version  uint64                `db:"version"`
	JoinedAt time.Time             `db:"joined_at"`
}

type RoleWithPoliciesProjection struct {
	Id          uint64               `db:"id"`
	ProjectId   *uint64              `db:"project_id"`
	Name        string               `db:"name"`
	Description *string              `db:"description"`
	Policies    []NamedRefProjection `db:"policies"`
	Version     uint64               `db:"version"`
	CreatedAt   time.Time            `db:"created_at"`
	UpdatedAt   *time.Time           `db:"updated_at"`
}

type NamedRefProjection struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

type ScopedApiKeyProjection struct {
	Id         uint64            `db:"id"`
	ProjectId  uint64            `db:"project_id"`
	Name       string            `db:"name"`
	KeyPrefix  string            `db:"key_prefix"`
	Scopes     []ScopeProjection `db:"scopes"`
	CreatedBy  string            `db:"created_by"`
	LastUsedAt *time.Time        `db:"last_used_at"`
	ExpiresAt  *time.Time        `db:"expires_at"`
	CreatedAt  time.Time         `db:"created_at"`
}

type ScopeProjection struct {
	ActionId uint64 `json:"action_id"`
	Action   string `json:"action"`
}

type AuthenticatedApiKeyProjection struct {
	Id         uint64     `db:"id"`
	Name       string     `db:"name"`
	ProjectId  uint64     `db:"project_id"`
	ProjectKey string     `db:"project_key"`
	Scopes     []string   `db:"scopes"`
	CreatedBy  uint64     `db:"created_by"`
	LastUsedAt *time.Time `db:"last_used_at"`
	ExpiresAt  *time.Time `db:"expires_at"`
	IsDeleted  bool       `db:"is_deleted"`
}

type OrganizationWithRoleProjection struct {
	MemberId  uint64                  `db:"member_id"`
	Id        uint64                  `db:"id"`
	Key       string                  `db:"key"`
	Name      string                  `db:"name"`
	Role      domain.OrganizationRole `db:"role"`
	CreatedAt time.Time               `db:"created_at"`
	UpdatedAt *time.Time              `db:"updated_at"`
}

type OrganizationWithCountsProjection struct {
	Id           uint64 `db:"id"`
	Key          string `db:"key"`
	Name         string `db:"name"`
	MemberCount  int    `db:"member_count"`
	ProjectCount int    `db:"project_count"`
}

type OrganizationMemberWithUserProjection struct {
	MemberId uint64                  `db:"member_id"`
	UserId   uint64                  `db:"user_id"`
	Name     string                  `db:"name"`
	Email    string                  `db:"email"`
	Image    string                  `db:"image"`
	Role     domain.OrganizationRole `db:"role"`
	JoinedAt time.Time               `db:"joined_at"`
}

type FlagVersionWithAuthorProjection struct {
	Version   uint64             `db:"version"`
	Snapshot  FlagSnapshotEntity `db:"snapshot"`
	CreatedBy string             `db:"created_by"`
	CreatedAt time.Time          `db:"created_at"`
}

type PendingOrganizationInvitationProjection struct {
	Id             uint64                  `db:"id"`
	OrganizationId uint64                  `db:"organization_id"`
	Organization   string                  `db:"organization"`
	Email          string                  `db:"email"`
	Role           domain.OrganizationRole `db:"role"`
	InvitedBy      string                  `db:"invited_by"`
	InvitedByEmail string                  `db:"invited_by_email"`
	ExpiresAt      time.Time               `db:"expires_at"`
	CreatedAt      time.Time               `db:"created_at"`
}

type AuditEventWithActorProjection struct {
	Id              uint64                `db:"id"`
	Type            domain.AuditEventType `db:"type"`
	TargetId        uint64                `db:"target_id"`
	TargetName      string                `db:"target_name"`
	ActorId         uint64                `db:"actor_id"`
	ActorName       string                `db:"actor_name"`
	ActorEmail      string                `db:"actor_email"`
	ActorImage      string                `db:"actor_image"`
	ApiKeyId        *uint64               `db:"api_key_id"`
	ApiKeyName      *string               `db:"api_key_name"`
	McpId           *uint64               `db:"mcp_id"`
	McpName         *string               `db:"mcp_name"`
	EnvironmentId   *uint64               `db:"environment_id"`
	EnvironmentKey  *string               `db:"environment_key"`
	EnvironmentName *string               `db:"environment_name"`
	CreatedAt       time.Time             `db:"created_at"`
}

type OAuthGrantProjection struct {
	OAuthGrantEntity
	ClientKey  string `db:"client_key"`
	ClientName string `db:"client_name"`
}

type ChangeRequestWithActorsProjection struct {
	ChangeRequestEntity
	AuthorName    string  `db:"author_name"`
	AuthorEmail   string  `db:"author_email"`
	AuthorImage   string  `db:"author_image"`
	ResolverName  *string `db:"resolver_name"`
	ResolverEmail *string `db:"resolver_email"`
	ResolverImage *string `db:"resolver_image"`
}
