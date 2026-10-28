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

type InUseProjection struct {
	InUse bool `db:"in_use"`
}

type IdProjection struct {
	Id uint64 `db:"id"`
}

type PendingInvitationProjection struct {
	Id        uint64    `db:"id"`
	ProjectId uint64    `db:"project_id"`
	Project   string    `db:"project"`
	Email     string    `db:"email"`
	RoleId    uint64    `db:"role_id"`
	Role      string    `db:"role"`
	InvitedBy string    `db:"invited_by"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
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

type OrganizationWithRoleProjection struct {
	MemberId  uint64                  `db:"member_id"`
	Id        uint64                  `db:"id"`
	Key       string                  `db:"key"`
	Name      string                  `db:"name"`
	Role      domain.OrganizationRole `db:"role"`
	CreatedAt time.Time               `db:"created_at"`
	UpdatedAt *time.Time              `db:"updated_at"`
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

type PendingOrganizationInvitationProjection struct {
	Id             uint64                  `db:"id"`
	OrganizationId uint64                  `db:"organization_id"`
	Organization   string                  `db:"organization"`
	Email          string                  `db:"email"`
	Role           domain.OrganizationRole `db:"role"`
	InvitedBy      string                  `db:"invited_by"`
	ExpiresAt      time.Time               `db:"expires_at"`
	CreatedAt      time.Time               `db:"created_at"`
}
