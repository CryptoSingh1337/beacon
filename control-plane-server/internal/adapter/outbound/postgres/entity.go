package postgres

import (
	"encoding/json"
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
	IsDeleted       bool                `db:"is_deleted"`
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

type UserTotpEntity struct {
	Id           uint64     `db:"id"`
	UserId       uint64     `db:"user_id"`
	Secret       string     `db:"secret"`
	EnabledAt    *time.Time `db:"enabled_at"`
	LastUsedStep uint64     `db:"last_used_step"`
	IsDeleted    bool       `db:"is_deleted"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    *time.Time `db:"updated_at"`
}

type ActionEntity struct {
	Id          uint64     `db:"id"`
	Name        string     `db:"name"`
	Description string     `db:"description"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type PolicyDocumentEntity struct {
	Schema     string            `json:"schema"`
	Statements []StatementEntity `json:"statements"`
}

type StatementEntity struct {
	Effect    domain.Effect `json:"effect"`
	Actions   []string      `json:"actions"`
	Resources []string      `json:"resources"`
}

type PolicyEntity struct {
	Id          uint64               `db:"id"`
	ProjectId   *uint64              `db:"project_id"`
	Name        string               `db:"name"`
	Description *string              `db:"description"`
	Document    PolicyDocumentEntity `db:"document"`
	Version     uint64               `db:"version"`
	IsDeleted   bool                 `db:"is_deleted"`
	CreatedBy   *uint64              `db:"created_by"`
	UpdatedBy   *uint64              `db:"updated_by"`
	CreatedAt   time.Time            `db:"created_at"`
	UpdatedAt   *time.Time           `db:"updated_at"`
}

type RoleEntity struct {
	Id          uint64     `db:"id"`
	ProjectId   *uint64    `db:"project_id"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	Version     uint64     `db:"version"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedBy   *uint64    `db:"created_by"`
	UpdatedBy   *uint64    `db:"updated_by"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type RolePolicyEntity struct {
	Id        uint64     `db:"id"`
	RoleId    uint64     `db:"role_id"`
	PolicyId  uint64     `db:"policy_id"`
	IsDeleted bool       `db:"is_deleted"`
	CreatedBy *uint64    `db:"created_by"`
	UpdatedBy *uint64    `db:"updated_by"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
}

type ProjectMemberEntity struct {
	Id        uint64                `db:"id"`
	ProjectId uint64                `db:"project_id"`
	UserId    uint64                `db:"user_id"`
	Policy    *PolicyDocumentEntity `db:"policy"`
	Version   uint64                `db:"version"`
	IsDeleted bool                  `db:"is_deleted"`
	CreatedBy uint64                `db:"created_by"`
	UpdatedBy *uint64               `db:"updated_by"`
	CreatedAt time.Time             `db:"created_at"`
	UpdatedAt *time.Time            `db:"updated_at"`
}

type MemberRoleEntity struct {
	Id        uint64     `db:"id"`
	MemberId  uint64     `db:"member_id"`
	RoleId    uint64     `db:"role_id"`
	IsDeleted bool       `db:"is_deleted"`
	CreatedBy uint64     `db:"created_by"`
	UpdatedBy *uint64    `db:"updated_by"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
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

type OrganizationEntity struct {
	Id        uint64     `db:"id"`
	Key       string     `db:"key"`
	Name      string     `db:"name"`
	IsDeleted bool       `db:"is_deleted"`
	CreatedBy uint64     `db:"created_by"`
	UpdatedBy *uint64    `db:"updated_by"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
}

type OrganizationMemberEntity struct {
	Id             uint64                  `db:"id"`
	OrganizationId uint64                  `db:"organization_id"`
	UserId         uint64                  `db:"user_id"`
	Role           domain.OrganizationRole `db:"role"`
	IsDeleted      bool                    `db:"is_deleted"`
	CreatedBy      uint64                  `db:"created_by"`
	UpdatedBy      *uint64                 `db:"updated_by"`
	CreatedAt      time.Time               `db:"created_at"`
	UpdatedAt      *time.Time              `db:"updated_at"`
}

type OrganizationInvitationEntity struct {
	Id             uint64                  `db:"id"`
	OrganizationId uint64                  `db:"organization_id"`
	Email          string                  `db:"email"`
	Role           domain.OrganizationRole `db:"role"`
	TokenHash      string                  `db:"token_hash"`
	ExpiresAt      time.Time               `db:"expires_at"`
	AcceptedAt     *time.Time              `db:"accepted_at"`
	IsDeleted      bool                    `db:"is_deleted"`
	CreatedBy      uint64                  `db:"created_by"`
	UpdatedBy      *uint64                 `db:"updated_by"`
	CreatedAt      time.Time               `db:"created_at"`
	UpdatedAt      *time.Time              `db:"updated_at"`
}

type ProjectEntity struct {
	Id             uint64     `db:"id"`
	Key            string     `db:"key"`
	Name           string     `db:"name"`
	Description    *string    `db:"description"`
	OrganizationId uint64     `db:"organization_id"`
	IsDeleted      bool       `db:"is_deleted"`
	CreatedBy      uint64     `db:"created_by"`
	UpdatedBy      *uint64    `db:"updated_by"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      *time.Time `db:"updated_at"`
}

type EnvironmentEntity struct {
	Id          uint64     `db:"id"`
	ProjectId   uint64     `db:"project_id"`
	Key         string     `db:"key"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	Protected   bool       `db:"protected"`
	Version     uint64     `db:"version"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedBy   uint64     `db:"created_by"`
	UpdatedBy   *uint64    `db:"updated_by"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type ChangeRequestEntity struct {
	Id            uint64                     `db:"id"`
	ProjectId     uint64                     `db:"project_id"`
	EnvironmentId *uint64                    `db:"environment_id"`
	Type          domain.ChangeRequestType   `db:"type"`
	Status        domain.ChangeRequestStatus `db:"status"`
	TargetName    string                     `db:"target_name"`
	Change        ChangeRequestChangeEntity  `db:"change"`
	IsDeleted     bool                       `db:"is_deleted"`
	CreatedBy     uint64                     `db:"created_by"`
	UpdatedBy     *uint64                    `db:"updated_by"`
	CreatedAt     time.Time                  `db:"created_at"`
	UpdatedAt     *time.Time                 `db:"updated_at"`
}

type ChangeRequestChangeEntity struct {
	Schema              string                       `json:"schema"`
	FlagId              uint64                       `json:"flag_id,omitzero"`
	SegmentId           uint64                       `json:"segment_id,omitzero"`
	Version             uint64                       `json:"version,omitzero"`
	RestoreVersion      uint64                       `json:"restore_version,omitzero"`
	SourceEnvironmentId uint64                       `json:"source_environment_id,omitzero"`
	Flags               []ChangeRequestFlagEntity    `json:"flags,omitzero"`
	Key                 string                       `json:"key,omitzero"`
	Name                string                       `json:"name,omitzero"`
	Description         *string                      `json:"description,omitzero"`
	Type                domain.FlagType              `json:"type,omitzero"`
	Enabled             *bool                        `json:"enabled,omitzero"`
	Tags                []string                     `json:"tags,omitzero"`
	Temporary           *bool                        `json:"temporary,omitzero"`
	Rules               []FlagRuleEntity             `json:"rules,omitzero"`
	Rollout             *FlagRolloutEntity           `json:"rollout,omitzero"`
	StartsAt            *time.Time                   `json:"starts_at,omitempty"`
	EndsAt              *time.Time                   `json:"ends_at,omitempty"`
	Expression          string                       `json:"expression,omitzero"`
	Before              *FlagPatchEntity             `json:"before,omitzero"`
	Segments            []ChangeRequestSegmentEntity `json:"segments,omitzero"`
}

type ChangeRequestFlagEntity struct {
	Id            uint64   `json:"id,omitzero"`
	Key           string   `json:"key"`
	Version       uint64   `json:"version"`
	TargetVersion *uint64  `json:"target_version,omitzero"`
	Tags          []string `json:"tags,omitzero"`
	Temporary     bool     `json:"temporary,omitzero"`
}

type ChangeRequestSegmentEntity struct {
	Id      uint64 `json:"id"`
	Key     string `json:"key"`
	Version uint64 `json:"version"`
}

type FlagPatchEntity struct {
	Enabled   *bool    `json:"enabled,omitzero"`
	Tags      []string `json:"tags,omitzero"`
	Temporary *bool    `json:"temporary,omitzero"`
}

type FlagEntity struct {
	Id              uint64             `db:"id"`
	EnvironmentId   uint64             `db:"environment_id"`
	Key             string             `db:"key"`
	Name            string             `db:"name"`
	Description     *string            `db:"description"`
	Type            domain.FlagType    `db:"type"`
	Enabled         bool               `db:"enabled"`
	Tags            []string           `db:"tags"`
	Temporary       bool               `db:"temporary"`
	Rules           []FlagRuleEntity   `db:"rules"`
	Rollout         *FlagRolloutEntity `db:"rollout"`
	SegmentKeys     []string           `db:"segment_keys"`
	AttributePaths  []string           `db:"attribute_paths"`
	StartsAt        time.Time          `db:"starts_at"`
	EndsAt          *time.Time         `db:"ends_at"`
	ArchivedAt      *time.Time         `db:"archived_at"`
	LastEvaluatedAt *time.Time         `db:"last_evaluated_at"`
	Version         uint64             `db:"version"`
	IsDeleted       bool               `db:"is_deleted"`
	CreatedBy       uint64             `db:"created_by"`
	UpdatedBy       *uint64            `db:"updated_by"`
	CreatedAt       time.Time          `db:"created_at"`
	UpdatedAt       *time.Time         `db:"updated_at"`
}

type ContextAttributeEntity struct {
	Id            uint64                      `db:"id"`
	ProjectId     uint64                      `db:"project_id"`
	Path          string                      `db:"path"`
	Type          domain.ContextAttributeType `db:"type"`
	Description   *string                     `db:"description"`
	AllowedValues []string                    `db:"allowed_values"`
	Identifier    bool                        `db:"identifier"`
	Version       uint64                      `db:"version"`
	IsDeleted     bool                        `db:"is_deleted"`
	CreatedBy     uint64                      `db:"created_by"`
	UpdatedBy     *uint64                     `db:"updated_by"`
	CreatedAt     time.Time                   `db:"created_at"`
	UpdatedAt     *time.Time                  `db:"updated_at"`
}

type FlagRuleEntity struct {
	Id         string          `json:"id"`
	Expression *string         `json:"expression"`
	Value      json.RawMessage `json:"value"`
}

type FlagSnapshotEntity struct {
	Schema      string             `json:"schema"`
	Name        string             `json:"name"`
	Description *string            `json:"description"`
	Rules       []FlagRuleEntity   `json:"rules"`
	Rollout     *FlagRolloutEntity `json:"rollout,omitempty"`
	StartsAt    time.Time          `json:"starts_at"`
	EndsAt      *time.Time         `json:"ends_at"`
}

type FlagVersionEntity struct {
	Id        uint64             `db:"id"`
	FlagId    uint64             `db:"flag_id"`
	Version   uint64             `db:"version"`
	Snapshot  FlagSnapshotEntity `db:"snapshot"`
	CreatedBy uint64             `db:"created_by"`
	CreatedAt time.Time          `db:"created_at"`
}

type RolloutStepEntity struct {
	AfterMinutes uint64  `json:"after_minutes"`
	Percentage   float64 `json:"percentage"`
}

type RolloutConfigEntity struct {
	Schema     string              `json:"schema"`
	Attribute  string              `json:"attribute"`
	Percentage *float64            `json:"percentage,omitempty"`
	Steps      []RolloutStepEntity `json:"steps,omitempty"`
}

type FlagRolloutEntity struct {
	Type     domain.RolloutStrategyType `json:"type"`
	Config   RolloutConfigEntity        `json:"config"`
	StartsAt *time.Time                 `json:"starts_at,omitempty"`
}

type RolloutStrategyEntity struct {
	Id          uint64                     `db:"id"`
	ProjectId   uint64                     `db:"project_id"`
	Name        string                     `db:"name"`
	Description *string                    `db:"description"`
	Type        domain.RolloutStrategyType `db:"type"`
	Config      RolloutConfigEntity        `db:"config"`
	Version     uint64                     `db:"version"`
	IsDeleted   bool                       `db:"is_deleted"`
	CreatedBy   uint64                     `db:"created_by"`
	UpdatedBy   *uint64                    `db:"updated_by"`
	CreatedAt   time.Time                  `db:"created_at"`
	UpdatedAt   *time.Time                 `db:"updated_at"`
}

type SegmentEntity struct {
	Id          uint64     `db:"id"`
	ProjectId   uint64     `db:"project_id"`
	Key         string     `db:"key"`
	Name        string     `db:"name"`
	Description *string    `db:"description"`
	Expression  string     `db:"expression"`
	Version     uint64     `db:"version"`
	IsDeleted   bool       `db:"is_deleted"`
	CreatedBy   uint64     `db:"created_by"`
	UpdatedBy   *uint64    `db:"updated_by"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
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

type OAuthClientEntity struct {
	Id                      uint64    `db:"id"`
	Key                     string    `db:"key"`
	Name                    string    `db:"name"`
	RedirectUris            []string  `db:"redirect_uris"`
	TokenEndpointAuthMethod string    `db:"token_endpoint_auth_method"`
	SecretHash              *string   `db:"secret_hash"`
	CreatedAt               time.Time `db:"created_at"`
}

type OAuthCodeEntity struct {
	Id            uint64     `db:"id"`
	CodeHash      string     `db:"code_hash"`
	OAuthClientId uint64     `db:"oauth_client_id"`
	UserId        uint64     `db:"user_id"`
	RedirectUri   string     `db:"redirect_uri"`
	CodeChallenge string     `db:"code_challenge"`
	ExpiresAt     time.Time  `db:"expires_at"`
	UsedAt        *time.Time `db:"used_at"`
	CreatedAt     time.Time  `db:"created_at"`
}

type OAuthGrantEntity struct {
	Id                    uint64     `db:"id"`
	UserId                uint64     `db:"user_id"`
	OAuthClientId         uint64     `db:"oauth_client_id"`
	RedirectUri           string     `db:"redirect_uri"`
	AccessTokenHash       string     `db:"access_token_hash"`
	AccessTokenExpiresAt  time.Time  `db:"access_token_expires_at"`
	RefreshTokenHash      string     `db:"refresh_token_hash"`
	RefreshTokenExpiresAt time.Time  `db:"refresh_token_expires_at"`
	LastUsedAt            *time.Time `db:"last_used_at"`
	IsDeleted             bool       `db:"is_deleted"`
	CreatedAt             time.Time  `db:"created_at"`
	UpdatedAt             *time.Time `db:"updated_at"`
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

type AuditEventEntity struct {
	Id             uint64                `db:"id"`
	OrganizationId *uint64               `db:"organization_id"`
	ProjectId      *uint64               `db:"project_id"`
	EnvironmentId  *uint64               `db:"environment_id"`
	Type           domain.AuditEventType `db:"type"`
	TargetId       uint64                `db:"target_id"`
	TargetName     string                `db:"target_name"`
	ApiKeyId       *uint64               `db:"api_key_id"`
	McpId          *uint64               `db:"mcp_id"`
	McpName        *string               `db:"mcp_name"`
	CreatedBy      uint64                `db:"created_by"`
	CreatedAt      time.Time             `db:"created_at"`
}
