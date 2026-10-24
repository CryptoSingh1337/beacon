package postgres

import (
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type UserEntity struct {
	Id                uint64     `db:"id"`
	Name              string     `db:"name"`
	Email             string     `db:"email"`
	Password          *string    `db:"password"`
	Image             string     `db:"image"`
	EmailVerifiedAt   *time.Time `db:"email_verified_at"`
	PasswordChangedAt *time.Time `db:"password_changed_at"`
	LockedUntil       *time.Time `db:"locked_until"`
	Version           uint64     `db:"version"`
	IsDeleted         bool       `db:"is_deleted"`
	CreatedAt         time.Time  `db:"created_at"`
	UpdatedAt         *time.Time `db:"updated_at"`
}

type UserIdentityEntity struct {
	Id              uint64              `db:"id"`
	UserId          uint64              `db:"user_id"`
	Provider        domain.AuthProvider `db:"provider"`
	ProviderSubject string              `db:"provider_subject"`
	CreatedAt       time.Time           `db:"created_at"`
	UpdatedAt       *time.Time          `db:"updated_at"`
}

type UserMetadataEntity struct {
	Id        uint64     `db:"id"`
	UserId    uint64     `db:"user_id"`
	Key       string     `db:"key"`
	Value     string     `db:"value"`
	IsDeleted bool       `db:"is_deleted"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
}

type RoleEntity struct {
	Id          uint64     `db:"id"`
	Name        string     `db:"name"`
	Description string     `db:"description"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type PermissionEntity struct {
	Id          uint64     `db:"id"`
	Name        string     `db:"name"`
	Description string     `db:"description"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type RolePermissionEntity struct {
	Id           uint64     `db:"id"`
	RoleId       uint64     `db:"role_id"`
	PermissionId uint64     `db:"permission_id"`
	IsDeleted    bool       `db:"is_deleted"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    *time.Time `db:"updated_at"`
}

type UserSubjectRoleEntity struct {
	Id          uint64             `db:"id"`
	UserId      uint64             `db:"user_id"`
	RoleId      uint64             `db:"role_id"`
	SubjectId   uint64             `db:"subject_id"`
	SubjectType domain.SubjectType `db:"subject_type"`
	IsDeleted   bool               `db:"is_deleted"`
	CreatedBy   uint64             `db:"created_by"`
	UpdatedBy   *uint64            `db:"updated_by"`
	CreatedAt   time.Time          `db:"created_at"`
	UpdatedAt   *time.Time         `db:"updated_at"`
}

type UserPermissionOverrideEntity struct {
	Id           uint64             `db:"id"`
	UserId       uint64             `db:"user_id"`
	PermissionId uint64             `db:"permission_id"`
	Effect       domain.Effect      `db:"effect"`
	SubjectType  domain.SubjectType `db:"subject_type"`
	SubjectId    uint64             `db:"subject_id"`
	IsDeleted    bool               `db:"is_deleted"`
	CreatedBy    uint64             `db:"created_by"`
	UpdatedBy    *uint64            `db:"updated_by"`
	CreatedAt    time.Time          `db:"created_at"`
	UpdatedAt    *time.Time         `db:"updated_at"`
}

type InvitationEntity struct {
	Id         uint64     `db:"id"`
	ProjectId  uint64     `db:"project_id"`
	Email      string     `db:"email"`
	RoleId     uint64     `db:"role_id"`
	TokenHash  string     `db:"token_hash"`
	ExpiresAt  time.Time  `db:"expires_at"`
	AcceptedAt *time.Time `db:"accepted_at"`
	IsDeleted  bool       `db:"is_deleted"`
	CreatedBy  uint64     `db:"created_by"`
	UpdatedBy  *uint64    `db:"updated_by"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  *time.Time `db:"updated_at"`
}

type ProjectEntity struct {
	Id          uint64     `db:"id"`
	Key         string     `db:"key"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedBy   uint64     `db:"created_by"`
	UpdatedBy   *uint64    `db:"updated_by"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type EnvironmentEntity struct {
	Id          uint64     `db:"id"`
	ProjectId   uint64     `db:"project_id"`
	Key         string     `db:"key"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedBy   uint64     `db:"created_by"`
	UpdatedBy   *uint64    `db:"updated_by"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type FlagEntity struct {
	Id              uint64          `db:"id"`
	EnvironmentId   uint64          `db:"environment_id"`
	Key             string          `db:"key"`
	Name            string          `db:"name"`
	Description     *string         `db:"description"`
	Type            domain.FlagType `db:"type"`
	Enabled         bool            `db:"enabled"`
	Expression      *string         `db:"expression"`
	Value           string          `db:"value"`
	StartsAt        time.Time       `db:"starts_at"`
	EndsAt          *time.Time      `db:"ends_at"`
	LastEvaluatedAt *time.Time      `db:"last_evaluated_at"`
	Version         uint64          `db:"version"`
	IsDeleted       bool            `db:"is_deleted"`
	CreatedBy       uint64          `db:"created_by"`
	UpdatedBy       *uint64         `db:"updated_by"`
	CreatedAt       time.Time       `db:"created_at"`
	UpdatedAt       *time.Time      `db:"updated_at"`
}

type FlagVersionEntity struct {
	Id        uint64    `db:"id"`
	FlagId    uint64    `db:"flag_id"`
	Version   uint64    `db:"version"`
	Snapshot  string    `db:"snapshot"`
	CreatedBy uint64    `db:"created_by"`
	CreatedAt time.Time `db:"created_at"`
}

type RolloutStrategyEntity struct {
	Id        uint64                     `db:"id"`
	FlagId    uint64                     `db:"flag_id"`
	Type      domain.RolloutStrategyType `db:"type"`
	Config    string                     `db:"config"`
	CreatedBy uint64                     `db:"created_by"`
	UpdatedBy *uint64                    `db:"updated_by"`
	CreatedAt time.Time                  `db:"created_at"`
	UpdatedAt *time.Time                 `db:"updated_at"`
}

type UserApiKeyEntity struct {
	Id         uint64     `db:"id"`
	UserId     uint64     `db:"user_id"`
	Name       string     `db:"name"`
	KeyHash    string     `db:"key_hash"`
	KeyPrefix  string     `db:"key_prefix"`
	LastUsedAt *time.Time `db:"last_used_at"`
	ExpiresAt  *time.Time `db:"expires_at"`
	IsDeleted  bool       `db:"is_deleted"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  *time.Time `db:"updated_at"`
}

type ApiKeyEntity struct {
	Id         uint64     `db:"id"`
	Name       string     `db:"name"`
	KeyHash    string     `db:"key_hash"`
	KeyPrefix  string     `db:"key_prefix"`
	ProjectId  uint64     `db:"project_id"`
	LastUsedAt *time.Time `db:"last_used_at"`
	ExpiresAt  *time.Time `db:"expires_at"`
	IsDeleted  bool       `db:"is_deleted"`
	CreatedBy  uint64     `db:"created_by"`
	UpdatedBy  *uint64    `db:"updated_by"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  *time.Time `db:"updated_at"`
}

type ApiKeyScopeEntity struct {
	Id           uint64    `db:"id"`
	ApiKeyId     uint64    `db:"api_key_id"`
	PermissionId uint64    `db:"permission_id"`
	IsDeleted    bool      `db:"is_deleted"`
	CreatedBy    uint64    `db:"created_by"`
	CreatedAt    time.Time `db:"created_at"`
}
