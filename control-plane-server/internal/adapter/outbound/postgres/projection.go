package postgres

import (
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type GrantProjection struct {
	SubjectType domain.SubjectType `db:"subject_type"`
	SubjectId   uint64             `db:"subject_id"`
	Role        string             `db:"role"`
	Permission  string             `db:"permission"`
	Effect      domain.Effect      `db:"effect"`
	Override    bool               `db:"is_override"`
}

type ProjectGrantProjection struct {
	ProjectId uint64 `db:"project_id"`
	GrantProjection
}

type PendingInvitationProjection struct {
	Id        uint64    `db:"id"`
	ProjectId uint64    `db:"project_id"`
	Project   string    `db:"project"`
	Email     string    `db:"email"`
	Role      string    `db:"role"`
	InvitedBy string    `db:"invited_by"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
}

type MemberProjection struct {
	UserId       uint64                         `db:"user_id"`
	Name         string                         `db:"name"`
	Email        string                         `db:"email"`
	Image        string                         `db:"image"`
	Role         string                         `db:"role"`
	Overrides    []PermissionOverrideProjection `db:"overrides"`
	Environments []MemberEnvironmentProjection  `db:"environments"`
	JoinedAt     time.Time                      `db:"joined_at"`
}

type PermissionOverrideProjection struct {
	PermissionId uint64        `json:"permission_id"`
	Permission   string        `json:"permission"`
	Effect       domain.Effect `json:"effect"`
}

type MemberEnvironmentProjection struct {
	EnvironmentId uint64                         `json:"environment_id"`
	Role          *string                        `json:"role"`
	Overrides     []PermissionOverrideProjection `json:"overrides"`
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
	PermissionId uint64 `json:"permission_id"`
	Permission   string `json:"permission"`
}
