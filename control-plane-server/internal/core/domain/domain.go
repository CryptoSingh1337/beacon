package domain

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type AuthProvider string

const (
	GOOGLE AuthProvider = "GOOGLE"
	GITHUB AuthProvider = "GITHUB"
)

type ResourceType string

const (
	PROJECT     ResourceType = "PROJECT"
	ENVIRONMENT ResourceType = "ENVIRONMENT"
)

type Effect string

const (
	ALLOW Effect = "ALLOW"
	DENY  Effect = "DENY"
)

type OrganizationRole string

const (
	OWNER  OrganizationRole = "OWNER"
	ADMIN  OrganizationRole = "ADMIN"
	MEMBER OrganizationRole = "MEMBER"
)

type FlagType string

const (
	BOOLEAN FlagType = "BOOLEAN"
	STRING  FlagType = "STRING"
	NUMBER  FlagType = "NUMBER"
	JSON    FlagType = "JSON"
)

type ContextAttributeType string

const (
	AttributeNumber     ContextAttributeType = "NUMBER"
	AttributeString     ContextAttributeType = "STRING"
	AttributeBoolean    ContextAttributeType = "BOOLEAN"
	AttributeNumberList ContextAttributeType = "NUMBER_LIST"
	AttributeStringList ContextAttributeType = "STRING_LIST"
)

type RuleWarningCode string

const (
	RuleWarningUnknownAttribute RuleWarningCode = "UNKNOWN_ATTRIBUTE"
	RuleWarningWrongType        RuleWarningCode = "WRONG_TYPE"
	RuleWarningUnexpectedValue  RuleWarningCode = "UNEXPECTED_VALUE"
	RuleWarningUnknownSegment   RuleWarningCode = "UNKNOWN_SEGMENT"
)

type RolloutStrategyType string

const (
	PERCENTAGE RolloutStrategyType = "PERCENTAGE"
	GRADUAL    RolloutStrategyType = "GRADUAL"
)

type AuditEventType string

const (
	AuditProjectUpdated         AuditEventType = "project.updated"
	AuditEnvironmentCreated     AuditEventType = "environment.created"
	AuditEnvironmentUpdated     AuditEventType = "environment.updated"
	AuditEnvironmentDeleted     AuditEventType = "environment.deleted"
	AuditEnvironmentProtected   AuditEventType = "environment.protected"
	AuditEnvironmentUnprotected AuditEventType = "environment.unprotected"
	AuditChangeRequestCreated   AuditEventType = "change_request.created"
	AuditChangeRequestApproved  AuditEventType = "change_request.approved"
	AuditChangeRequestClosed    AuditEventType = "change_request.closed"
	AuditMemberJoined           AuditEventType = "member.joined"
	AuditMemberRolesChanged     AuditEventType = "member.roles_changed"
	AuditMemberPolicyChanged    AuditEventType = "member.policy_changed"
	AuditMemberRemoved          AuditEventType = "member.removed"
	AuditMemberLeft             AuditEventType = "member.left"
	AuditInvitationCreated      AuditEventType = "invitation.created"
	AuditInvitationRevoked      AuditEventType = "invitation.revoked"
	AuditRoleCreated            AuditEventType = "role.created"
	AuditRoleUpdated            AuditEventType = "role.updated"
	AuditRoleDeleted            AuditEventType = "role.deleted"
	AuditPolicyCreated          AuditEventType = "policy.created"
	AuditPolicyUpdated          AuditEventType = "policy.updated"
	AuditPolicyDeleted          AuditEventType = "policy.deleted"
	AuditApiKeyCreated          AuditEventType = "api_key.created"
	AuditApiKeyRevoked          AuditEventType = "api_key.revoked"
	AuditAttributeCreated       AuditEventType = "attribute.created"
	AuditAttributeUpdated       AuditEventType = "attribute.updated"
	AuditAttributeDeleted       AuditEventType = "attribute.deleted"
	AuditRolloutStrategyCreated AuditEventType = "rollout_strategy.created"
	AuditRolloutStrategyUpdated AuditEventType = "rollout_strategy.updated"
	AuditRolloutStrategyDeleted AuditEventType = "rollout_strategy.deleted"
	AuditSegmentCreated         AuditEventType = "segment.created"
	AuditSegmentUpdated         AuditEventType = "segment.updated"
	AuditSegmentDeleted         AuditEventType = "segment.deleted"
	AuditFlagCreated            AuditEventType = "flag.created"
	AuditFlagUpdated            AuditEventType = "flag.updated"
	AuditFlagRestored           AuditEventType = "flag.restored"
	AuditFlagEnabled            AuditEventType = "flag.enabled"
	AuditFlagDisabled           AuditEventType = "flag.disabled"
	AuditFlagArchived           AuditEventType = "flag.archived"
	AuditFlagUnarchived         AuditEventType = "flag.unarchived"
	AuditFlagPromoted           AuditEventType = "flag.promoted"
	AuditFlagDeleted            AuditEventType = "flag.deleted"

	AuditOrganizationCreated           AuditEventType = "organization.created"
	AuditOrganizationUpdated           AuditEventType = "organization.updated"
	AuditOrganizationDeleted           AuditEventType = "organization.deleted"
	AuditOrganizationMemberJoined      AuditEventType = "organization_member.joined"
	AuditOrganizationMemberRoleChanged AuditEventType = "organization_member.role_changed"
	AuditOrganizationMemberRemoved     AuditEventType = "organization_member.removed"
	AuditOrganizationMemberLeft        AuditEventType = "organization_member.left"
	AuditOrganizationInvitationCreated AuditEventType = "organization_invitation.created"
	AuditOrganizationInvitationRevoked AuditEventType = "organization_invitation.revoked"
	AuditProjectCreated                AuditEventType = "project.created"
	AuditProjectDeleted                AuditEventType = "project.deleted"
)

const (
	EmailVerificationExpiresAt = "email_verification_expires_at"
	PasswordResetEmailSentAt   = "password_reset_email_sent_at"
	FailedSignInAttempts       = "failed_sign_in_attempts"
	FailedTotpAttempts         = "failed_totp_attempts"
)

const (
	OwnerRole  = "OWNER"
	EditorRole = "EDITOR"
	ViewerRole = "VIEWER"
)

const (
	ApiKeyPrefix           = "bcn_"
	UserApiKeyPrefix       = "bcn_u_"
	OAuthAccessTokenPrefix = "bcn_o_"
)

const (
	ProjectRead           = "project:read"
	ProjectUpdate         = "project:update"
	ProjectDelete         = "project:delete"
	EnvironmentRead       = "environment:read"
	EnvironmentCreate     = "environment:create"
	EnvironmentUpdate     = "environment:update"
	EnvironmentDelete     = "environment:delete"
	MemberInvite          = "member:invite"
	MemberRemove          = "member:remove"
	FlagCreate            = "flag:create"
	FlagUpdate            = "flag:update"
	FlagDelete            = "flag:delete"
	AttributeManage       = "attribute:manage"
	RolloutStrategyManage = "rollout_strategy:manage"
	SegmentManage         = "segment:manage"
	ProjectAuditLogRead   = "project_audit_log:read"
	ChangeRequestApprove  = "change_request:approve"
)

const (
	RoleManage         = "role:manage"
	PolicyManage       = "policy:manage"
	MemberManage       = "member:manage"
	ApiKeyRead         = "api_key:read"
	ApiKeyCreate       = "api_key:create"
	ApiKeyRevoke       = "api_key:revoke"
	EnvironmentProtect = "environment:protect"
)

const (
	OrganizationRead         = "organization:read"
	OrganizationUpdate       = "organization:update"
	OrganizationDelete       = "organization:delete"
	OrganizationMemberManage = "organization_member:manage"
	OrganizationAuditLogRead = "organization_audit_log:read"
	ProjectCreate            = "project:create"
)

var OrganizationRoleActions = map[OrganizationRole][]string{
	OWNER:  {OrganizationRead, OrganizationUpdate, OrganizationDelete, OrganizationMemberManage, OrganizationAuditLogRead, ProjectCreate},
	ADMIN:  {OrganizationRead, OrganizationUpdate, OrganizationMemberManage, OrganizationAuditLogRead, ProjectCreate},
	MEMBER: {OrganizationRead},
}

var ActionResourceTypes = map[string]ResourceType{
	ProjectRead:           PROJECT,
	ProjectUpdate:         PROJECT,
	ProjectDelete:         PROJECT,
	EnvironmentCreate:     PROJECT,
	MemberInvite:          PROJECT,
	MemberRemove:          PROJECT,
	AttributeManage:       PROJECT,
	RolloutStrategyManage: PROJECT,
	SegmentManage:         PROJECT,
	ProjectAuditLogRead:   PROJECT,
	EnvironmentRead:       ENVIRONMENT,
	EnvironmentUpdate:     ENVIRONMENT,
	EnvironmentDelete:     ENVIRONMENT,
	FlagCreate:            ENVIRONMENT,
	FlagUpdate:            ENVIRONMENT,
	FlagDelete:            ENVIRONMENT,
	ChangeRequestApprove:  ENVIRONMENT,
}

const PolicySchema = "v1"

const FlagSnapshotSchema = "v1"

const ChangeRequestSchema = "v1"

const RolloutConfigSchema = "v1"

func ProjectResource(projectKey string) string {
	return "project/" + projectKey
}

func EnvironmentResource(projectKey string, environmentKey string) string {
	return ProjectResource(projectKey) + "/environment/" + environmentKey
}

func ParentResource(resource string) string {
	segments := strings.Split(resource, "/")
	if len(segments) <= 2 {
		return ""
	}
	return strings.Join(segments[:len(segments)-2], "/")
}

const (
	DefaultPageLimit = 50
	MaxPageLimit     = 100
)

type Page[T any] struct {
	Items      []T
	NextCursor *uint64
}

func NewPageRequest(cursor uint64, limit int) (PageRequest, error) {
	if limit < 1 || limit > MaxPageLimit {
		return PageRequest{}, fmt.Errorf("%w: limit must be between 1 and %d", ErrInvalidInput, MaxPageLimit)
	}
	if cursor > math.MaxInt64 {
		return PageRequest{}, fmt.Errorf("%w: cursor must be at most %d", ErrInvalidInput, uint64(math.MaxInt64))
	}
	return PageRequest{Cursor: cursor, Limit: limit}, nil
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
	IsDeleted       bool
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

type UserTotp struct {
	Id           uint64
	UserId       uint64
	Secret       string
	EnabledAt    *time.Time
	LastUsedStep uint64
	IsDeleted    bool
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

type TotpSetup struct {
	Secret string
	Uri    string
	QrCode string
}

type TotpStatus struct {
	Enabled           bool
	RecoveryCodesLeft int
}

type SignInResult struct {
	AccessToken  string
	RefreshToken string
	MfaToken     string
}

type Action struct {
	Id          uint64
	Name        string
	Description string
	IsDeleted   bool
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type Statement struct {
	Effect    Effect
	Actions   []string
	Resources []string
}

type PolicyDocument struct {
	Schema     string
	Statements []Statement
}

type Policy struct {
	Id          uint64
	ProjectId   *uint64
	Name        string
	Description *string
	Document    PolicyDocument
	Version     uint64
	IsDeleted   bool
	CreatedBy   *uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type Role struct {
	Id          uint64
	ProjectId   *uint64
	Name        string
	Description *string
	Version     uint64
	IsDeleted   bool
	CreatedBy   *uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type RoleWithPolicies struct {
	Id          uint64
	ProjectId   *uint64
	Name        string
	Description *string
	Policies    []PolicyRef
	Version     uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type PolicyRef struct {
	Id   uint64
	Name string
}

type RolePolicy struct {
	Id        uint64
	RoleId    uint64
	PolicyId  uint64
	IsDeleted bool
	CreatedBy *uint64
	UpdatedBy *uint64
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type ProjectMember struct {
	Id        uint64
	ProjectId uint64
	UserId    uint64
	Policy    *PolicyDocument
	Version   uint64
	IsDeleted bool
	CreatedBy uint64
	UpdatedBy *uint64
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type MemberRole struct {
	Id        uint64
	MemberId  uint64
	RoleId    uint64
	IsDeleted bool
	CreatedBy uint64
	UpdatedBy *uint64
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type Access struct {
	ProjectId  uint64
	ProjectKey string
	Owner      bool
	Roles      []string
	Documents  []PolicyDocument
}

type Target struct {
	Project     Project
	Environment *Environment
	Access      Access
}

type Member struct {
	UserId   uint64
	Name     string
	Email    string
	Image    string
	Roles    []RoleRef
	Policy   *PolicyDocument
	Version  uint64
	JoinedAt time.Time
}

type RoleRef struct {
	Id   uint64
	Name string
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
	Id             uint64
	ProjectId      uint64
	Project        string
	Email          string
	RoleId         uint64
	Role           string
	InvitedBy      string
	InvitedByEmail string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type Organization struct {
	Id        uint64
	Key       string
	Name      string
	IsDeleted bool
	CreatedBy uint64
	UpdatedBy *uint64
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type OrganizationWithRole struct {
	Id        uint64
	Key       string
	Name      string
	Role      OrganizationRole
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type OrganizationWithCounts struct {
	Id           uint64
	Key          string
	Name         string
	MemberCount  int
	ProjectCount int
}

type OrganizationMember struct {
	Id             uint64
	OrganizationId uint64
	UserId         uint64
	Role           OrganizationRole
	IsDeleted      bool
	CreatedBy      uint64
	UpdatedBy      *uint64
	CreatedAt      time.Time
	UpdatedAt      *time.Time
}

type OrganizationMemberWithUser struct {
	UserId   uint64
	Name     string
	Email    string
	Image    string
	Role     OrganizationRole
	JoinedAt time.Time
}

type OrganizationInvitation struct {
	Id             uint64
	OrganizationId uint64
	Email          string
	Role           OrganizationRole
	TokenHash      string
	ExpiresAt      time.Time
	AcceptedAt     *time.Time
	IsDeleted      bool
	CreatedBy      uint64
	UpdatedBy      *uint64
	CreatedAt      time.Time
	UpdatedAt      *time.Time
}

type PendingOrganizationInvitation struct {
	Id             uint64
	OrganizationId uint64
	Organization   string
	Email          string
	Role           OrganizationRole
	InvitedBy      string
	InvitedByEmail string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

type Project struct {
	Id             uint64
	Key            string
	Name           string
	Description    *string
	OrganizationId uint64
	IsDeleted      bool
	CreatedBy      uint64
	UpdatedBy      *uint64
	CreatedAt      time.Time
	UpdatedAt      *time.Time
}

type Environment struct {
	Id          uint64
	ProjectId   uint64
	Key         string
	Name        string
	Description *string
	Protected   bool
	Version     uint64
	IsDeleted   bool
	CreatedBy   uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type ChangeRequestType string

const (
	ChangeRequestFlagCreate    ChangeRequestType = "FLAG_CREATE"
	ChangeRequestFlagUpdate    ChangeRequestType = "FLAG_UPDATE"
	ChangeRequestFlagPatch     ChangeRequestType = "FLAG_PATCH"
	ChangeRequestFlagRestore   ChangeRequestType = "FLAG_RESTORE"
	ChangeRequestFlagArchive   ChangeRequestType = "FLAG_ARCHIVE"
	ChangeRequestFlagUnarchive ChangeRequestType = "FLAG_UNARCHIVE"
	ChangeRequestFlagPromote   ChangeRequestType = "FLAG_PROMOTE"
	ChangeRequestFlagDelete    ChangeRequestType = "FLAG_DELETE"
	ChangeRequestSegmentUpdate ChangeRequestType = "SEGMENT_UPDATE"
)

type ChangeRequestStatus string

const (
	ChangeRequestPending ChangeRequestStatus = "PENDING"
	ChangeRequestApplied ChangeRequestStatus = "APPLIED"
	ChangeRequestClosed  ChangeRequestStatus = "CLOSED"
)

type ChangeRequest struct {
	Id            uint64
	ProjectId     uint64
	EnvironmentId *uint64
	Type          ChangeRequestType
	Status        ChangeRequestStatus
	TargetName    string
	Change        ChangeRequestChange
	IsDeleted     bool
	CreatedBy     uint64
	UpdatedBy     *uint64
	CreatedAt     time.Time
	UpdatedAt     *time.Time
}

type ChangeRequestChange struct {
	Schema              string
	FlagId              uint64
	SegmentId           uint64
	Version             uint64
	RestoreVersion      uint64
	SourceEnvironmentId uint64
	Flags               []ChangeRequestFlag
	Key                 string
	Name                string
	Description         *string
	Type                FlagType
	Enabled             *bool
	Tags                []string
	Temporary           *bool
	Rules               []FlagRule
	Rollout             *FlagRollout
	StartsAt            *time.Time
	EndsAt              *time.Time
	Expression          string
	Before              *FlagPatch
	Segments            []ChangeRequestSegment
}

type ChangeRequestFlag struct {
	Id            uint64
	Key           string
	Version       uint64
	TargetVersion *uint64
	Tags          []string
	Temporary     bool
}

type ChangeRequestSegment struct {
	Id      uint64
	Key     string
	Version uint64
}

type ChangeRequestWithActors struct {
	ChangeRequest
	Author   AuditActor
	Resolver *AuditActor
}

type ChangeRequestFilter struct {
	Status                 ChangeRequestStatus
	EnvironmentId          *uint64
	ReadableEnvironmentIds []uint64
}

type Flag struct {
	Id              uint64
	EnvironmentId   uint64
	Key             string
	Name            string
	Description     *string
	Type            FlagType
	Enabled         bool
	Tags            []string
	Temporary       bool
	Rules           []FlagRule
	Rollout         *FlagRollout
	SegmentKeys     []string
	AttributePaths  []string
	StartsAt        time.Time
	EndsAt          *time.Time
	ArchivedAt      *time.Time
	LastEvaluatedAt *time.Time
	Version         uint64
	IsDeleted       bool
	CreatedBy       uint64
	UpdatedBy       *uint64
	CreatedAt       time.Time
	UpdatedAt       *time.Time
}

type FlagSummary struct {
	Id            uint64
	EnvironmentId uint64
	Key           string
	Name          string
	Description   *string
	Type          FlagType
	Enabled       bool
	Tags          []string
	Temporary     bool
	Rollout       *FlagRollout
	StartsAt      time.Time
	EndsAt        *time.Time
	ArchivedAt    *time.Time
}

type FlagRule struct {
	Id         string
	Expression *string
	Value      string
}

type FlagFilter struct {
	Search   string
	Tags     []string
	Archived bool
}

type FlagPatch struct {
	Enabled   *bool
	Tags      []string
	Temporary *bool
}

type FlagComparison struct {
	Source Flag
	Target *Flag
}

type FlagTestReason string

const (
	FlagTestDisabled     FlagTestReason = "DISABLED"
	FlagTestNotStarted   FlagTestReason = "NOT_STARTED"
	FlagTestEnded        FlagTestReason = "ENDED"
	FlagTestNotInRollout FlagTestReason = "NOT_IN_ROLLOUT"
	FlagTestNoMatch      FlagTestReason = "NO_MATCH"
	FlagTestMatched      FlagTestReason = "MATCHED"
)

type RuleResult struct {
	Id      string
	Matched bool
	Err     error
}

type EvaluationInput struct {
	Rules    []FlagRule
	Segments []Segment
	Rollout  *RolloutInput
	Data     map[string]any
}

type RolloutInput struct {
	Seed       string
	Attribute  string
	Percentage float64
}

type RuleEvaluation struct {
	RuleId  string
	Rules   []RuleResult
	Rollout *RolloutEvaluation
}

type RolloutEvaluation struct {
	Bucket   float64
	Included bool
	Err      error
}

type FlagRolloutTest struct {
	Percentage float64
	Evaluation RolloutEvaluation
}

type SdkTokens struct {
	ConnectionToken   string
	SubscriptionToken string
	Channel           string
	ExpiresAt         time.Time
}

type StreamPosition struct {
	Offset uint64
	Epoch  string
}

type SdkState struct {
	Position StreamPosition
	Flags    []Flag
}

type FlagTest struct {
	Reason  FlagTestReason
	RuleId  string
	Value   *string
	Rules   []RuleResult
	Rollout *FlagRolloutTest
}

type FlagVersion struct {
	Id        uint64
	FlagId    uint64
	Version   uint64
	Snapshot  FlagSnapshot
	CreatedBy uint64
	CreatedAt time.Time
}

type FlagSnapshot struct {
	Schema      string
	Name        string
	Description *string
	Rules       []FlagRule
	Rollout     *FlagRollout
	StartsAt    time.Time
	EndsAt      *time.Time
}

type FlagVersionWithAuthor struct {
	Version   uint64
	Snapshot  FlagSnapshot
	CreatedBy string
	CreatedAt time.Time
}

type ContextAttribute struct {
	Id            uint64
	ProjectId     uint64
	Path          string
	Type          ContextAttributeType
	Description   *string
	AllowedValues []string
	Identifier    bool
	Version       uint64
	IsDeleted     bool
	CreatedBy     uint64
	UpdatedBy     *uint64
	CreatedAt     time.Time
	UpdatedAt     *time.Time
}

type ContextAttributeImport struct {
	Added   []ContextAttribute
	Skipped []SkippedAttribute
}

type SkippedAttribute struct {
	Path   string
	Reason string
}

type RuleAttribute struct {
	Path   string
	Type   ContextAttributeType
	Values []any
}

type RuleInspection struct {
	Attributes []RuleAttribute
	Segments   []string
}

type FlagRef struct {
	Id             uint64
	Key            string
	Name           string
	EnvironmentId  uint64
	EnvironmentKey string
}

type RuleCheck struct {
	Err      error
	Warnings []RuleWarning
}

type RuleWarning struct {
	Code    RuleWarningCode
	Path    string
	Message string
}

type RolloutStep struct {
	AfterMinutes uint64
	Percentage   float64
}

type RolloutConfig struct {
	Schema     string
	Attribute  string
	Percentage *float64
	Steps      []RolloutStep
}

type FlagRollout struct {
	Type     RolloutStrategyType
	Config   RolloutConfig
	StartsAt *time.Time
}

type RolloutStrategy struct {
	Id          uint64
	ProjectId   uint64
	Name        string
	Description *string
	Type        RolloutStrategyType
	Config      RolloutConfig
	Version     uint64
	IsDeleted   bool
	CreatedBy   uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type Segment struct {
	Id          uint64
	ProjectId   uint64
	Key         string
	Name        string
	Description *string
	Expression  string
	Version     uint64
	IsDeleted   bool
	CreatedBy   uint64
	UpdatedBy   *uint64
	CreatedAt   time.Time
	UpdatedAt   *time.Time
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
	ActionId uint64
	Action   string
}

type AuthenticatedApiKey struct {
	Id         uint64
	Name       string
	ProjectId  uint64
	ProjectKey string
	Scopes     []string
	CreatedBy  uint64
	LastUsedAt *time.Time
	ExpiresAt  *time.Time
	IsDeleted  bool
}

type OAuthClient struct {
	Id                      uint64
	Key                     string
	Name                    string
	RedirectUris            []string
	TokenEndpointAuthMethod string
	SecretHash              *string
	CreatedAt               time.Time
}

const (
	OAuthAuthNone              = "none"
	OAuthAuthClientSecretPost  = "client_secret_post"
	OAuthAuthClientSecretBasic = "client_secret_basic"
)

var OAuthAuthMethods = []string{OAuthAuthNone, OAuthAuthClientSecretPost, OAuthAuthClientSecretBasic}

const (
	OAuthGrantAuthorizationCode = "authorization_code"
	OAuthGrantRefreshToken      = "refresh_token"
	OAuthResponseTypeCode       = "code"
	OAuthCodeChallengeS256      = "S256"
	OAuthScope                  = "mcp"
)

type OAuthCode struct {
	Id            uint64
	CodeHash      string
	OAuthClientId uint64
	UserId        uint64
	RedirectUri   string
	CodeChallenge string
	ExpiresAt     time.Time
	UsedAt        *time.Time
	CreatedAt     time.Time
}

type OAuthGrant struct {
	Id                    uint64
	UserId                uint64
	OAuthClientId         uint64
	ClientKey             string
	ClientName            string
	RedirectUri           string
	AccessTokenHash       string
	AccessTokenExpiresAt  time.Time
	RefreshTokenHash      string
	RefreshTokenExpiresAt time.Time
	LastUsedAt            *time.Time
	IsDeleted             bool
	CreatedAt             time.Time
	UpdatedAt             *time.Time
}

type OAuthTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

type AuditEvent struct {
	Id             uint64
	OrganizationId *uint64
	ProjectId      *uint64
	EnvironmentId  *uint64
	Type           AuditEventType
	TargetId       uint64
	TargetName     string
	ApiKeyId       *uint64
	Mcp            *AuditMcp
	CreatedBy      uint64
	CreatedAt      time.Time
}

type AuditEventWithActor struct {
	Id          uint64
	Type        AuditEventType
	TargetId    uint64
	TargetName  string
	Actor       AuditActor
	ApiKey      *AuditApiKey
	Mcp         *AuditMcp
	Environment *AuditEnvironment
	CreatedAt   time.Time
}

type AuditApiKey struct {
	Id   uint64
	Name string
}

type AuditMcp struct {
	Id   uint64
	Name string
}

type AuditActor struct {
	UserId uint64
	Name   string
	Email  string
	Image  string
}

type AuditEnvironment struct {
	Id   uint64
	Key  string
	Name string
}
