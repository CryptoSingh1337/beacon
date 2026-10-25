package domain

import (
	"slices"
	"time"
)

type AuthProvider string

const (
	GOOGLE AuthProvider = "GOOGLE"
	GITHUB AuthProvider = "GITHUB"
)

type SubjectType string

const (
	PROJECT     SubjectType = "PROJECT"
	ENVIRONMENT SubjectType = "ENVIRONMENT"
)

type Effect string

const (
	ALLOW Effect = "ALLOW"
	DENY  Effect = "DENY"
)

type FlagType string

const (
	BOOLEAN FlagType = "BOOLEAN"
	STRING  FlagType = "STRING"
	NUMBER  FlagType = "NUMBER"
	JSON    FlagType = "JSON"
)

type RolloutStrategyType string

const (
	PERCENTAGE RolloutStrategyType = "PERCENTAGE"
	GRADUAL    RolloutStrategyType = "GRADUAL"
)

const (
	EmailVerificationExpiresAt = "email_verification_expires_at"
	FailedSignInAttempts       = "failed_sign_in_attempts"
)

const (
	OwnerRole  = "OWNER"
	EditorRole = "EDITOR"
	ViewerRole = "VIEWER"
)

const (
	ProjectRead       = "project:read"
	ProjectUpdate     = "project:update"
	ProjectDelete     = "project:delete"
	EnvironmentRead   = "environment:read"
	EnvironmentCreate = "environment:create"
	EnvironmentUpdate = "environment:update"
	EnvironmentDelete = "environment:delete"
	MemberInvite      = "member:invite"
	MemberUpdate      = "member:update"
	MemberRemove      = "member:remove"
	ApiKeyRead        = "api_key:read"
	ApiKeyCreate      = "api_key:create"
	ApiKeyRevoke      = "api_key:revoke"
	FlagCreate        = "flag:create"
	FlagUpdate        = "flag:update"
	FlagDelete        = "flag:delete"
)

var environmentPermissions = []string{EnvironmentRead, FlagCreate, FlagUpdate, FlagDelete}

func PermissionSubjectType(permission string) SubjectType {
	if slices.Contains(environmentPermissions, permission) {
		return ENVIRONMENT
	}
	return PROJECT
}

type User struct {
	Id                uint64
	Name              string
	Email             string
	Password          *string
	Image             string
	EmailVerifiedAt   *time.Time
	PasswordChangedAt *time.Time
	LockedUntil       *time.Time
	Version           uint64
	IsDeleted         bool
	CreatedAt         time.Time
	UpdatedAt         *time.Time
}

type UserIdentity struct {
	Id              uint64
	UserId          uint64
	Provider        AuthProvider
	ProviderSubject string
	CreatedAt       time.Time
	UpdatedAt       *time.Time
}

type ExternalIdentity struct {
	Provider      AuthProvider
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	Picture       string
}

type UserMetadata struct {
	Id        uint64
	UserId    uint64
	Key       string
	Value     string
	IsDeleted bool
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type Role struct {
	Id          uint64
	Name        string
	Description string
	IsDeleted   bool
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type Permission struct {
	Id          uint64
	Name        string
	Description string
	IsDeleted   bool
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type RolePermission struct {
	Id           uint64
	RoleId       uint64
	PermissionId uint64
	IsDeleted    bool
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

type UserSubjectRole struct {
	Id          uint64
	UserId      uint64
	RoleId      uint64
	SubjectId   uint64
	SubjectType SubjectType
	IsDeleted   bool
	CreatedBy   uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type UserPermissionOverride struct {
	Id           uint64
	UserId       uint64
	PermissionId uint64
	Effect       Effect
	SubjectType  SubjectType
	SubjectId    uint64
	IsDeleted    bool
	CreatedBy    uint64
	UpdatedBy    *uint64
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

type Grant struct {
	SubjectType SubjectType
	SubjectId   uint64
	Role        string
	Permission  string
	Effect      Effect
	Override    bool
}

type ProjectAccess struct {
	ProjectId    uint64
	Role         string
	Permissions  []string
	Environments []EnvironmentAccess
}

type EnvironmentAccess struct {
	EnvironmentId uint64
	Role          string
	Permissions   []string
}

type Member struct {
	UserId       uint64
	Name         string
	Email        string
	Image        string
	Role         string
	Overrides    []PermissionOverride
	Environments []MemberEnvironment
	JoinedAt     time.Time
}

type MemberEnvironment struct {
	EnvironmentId uint64
	Role          *string
	Overrides     []PermissionOverride
}

type PermissionOverride struct {
	PermissionId uint64
	Permission   string
	Effect       Effect
}

type Invitation struct {
	Id         uint64
	ProjectId  uint64
	Email      string
	RoleId     uint64
	TokenHash  string
	ExpiresAt  time.Time
	AcceptedAt *time.Time
	IsDeleted  bool
	CreatedBy  uint64
	UpdatedBy  *uint64
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

type PendingInvitation struct {
	Id        uint64
	ProjectId uint64
	Project   string
	Email     string
	Role      string
	InvitedBy string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type Project struct {
	Id          uint64
	Key         string
	Name        string
	Description *string
	IsDeleted   bool
	CreatedBy   uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type Environment struct {
	Id          uint64
	ProjectId   uint64
	Key         string
	Name        string
	Description *string
	IsDeleted   bool
	CreatedBy   uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type Flag struct {
	Id              uint64
	EnvironmentId   uint64
	Key             string
	Name            string
	Description     *string
	Type            FlagType
	Enabled         bool
	Expression      *string
	Value           string
	StartsAt        time.Time
	EndsAt          *time.Time
	LastEvaluatedAt *time.Time
	Version         uint64
	IsDeleted       bool
	CreatedBy       uint64
	UpdatedBy       *uint64
	CreatedAt       time.Time
	UpdatedAt       *time.Time
}

type FlagVersion struct {
	Id        uint64
	FlagId    uint64
	Version   uint64
	Snapshot  string
	CreatedBy uint64
	CreatedAt time.Time
}

type RolloutStrategy struct {
	Id        uint64
	FlagId    uint64
	Type      RolloutStrategyType
	Config    string
	CreatedBy uint64
	UpdatedBy *uint64
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type UserApiKey struct {
	Id         uint64
	UserId     uint64
	Name       string
	KeyHash    string
	KeyPrefix  string
	LastUsedAt *time.Time
	ExpiresAt  *time.Time
	IsDeleted  bool
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

type ApiKey struct {
	Id         uint64
	Name       string
	KeyHash    string
	KeyPrefix  string
	ProjectId  uint64
	LastUsedAt *time.Time
	ExpiresAt  *time.Time
	IsDeleted  bool
	CreatedBy  uint64
	UpdatedBy  *uint64
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

type ApiKeyScope struct {
	Id           uint64
	ApiKeyId     uint64
	PermissionId uint64
	IsDeleted    bool
	CreatedBy    uint64
	CreatedAt    time.Time
}

type ScopedApiKey struct {
	Id         uint64
	ProjectId  uint64
	Name       string
	KeyPrefix  string
	Scopes     []Scope
	CreatedBy  string
	LastUsedAt *time.Time
	ExpiresAt  *time.Time
	CreatedAt  time.Time
}

type Scope struct {
	PermissionId uint64
	Permission   string
}
