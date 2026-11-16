package domain

import "time"

type SignUpCommand struct {
	Name     string
	Email    string
	Password string
}

type GoogleSignInCommand struct {
	IdToken string
}

type VerifyEmailCommand struct {
	Token string
}

type ForgotPasswordCommand struct {
	Email string
}

type ResetPasswordCommand struct {
	Token    string
	Password string
}

type ChangePasswordCommand struct {
	Email           string
	CurrentPassword string
	NewPassword     string
	Ip              string
}

type SignOutAllCommand struct {
	UserId uint64
}

type SignInWithCodeCommand struct {
	MfaToken string
	Code     string
}

type StartTotpSetupCommand struct {
	UserId      uint64
	Email       string
	HasPassword bool
	Password    string
	Ip          string
}

type EnableTotpCommand struct {
	UserId uint64
	Name   string
	Email  string
	Code   string
}

type DisableTotpCommand struct {
	UserId uint64
	Name   string
	Email  string
	Code   string
}

type DeleteAccountCommand struct {
	UserId uint64
	Code   string
}

type UpdateProfileCommand struct {
	UserId      uint64
	CurrentName string
	Name        string
	Image       string
}

type CreateProjectCommand struct {
	UserId         uint64
	OrganizationId uint64
	Name           string
	Description    *string
}

type UpdateProjectCommand struct {
	UserId      uint64
	ProjectId   uint64
	Name        string
	Description *string
}

type DeleteProjectCommand struct {
	UserId    uint64
	ProjectId uint64
}

type CreateEnvironmentCommand struct {
	UserId      uint64
	ProjectId   uint64
	Name        string
	Description *string
}

type UpdateEnvironmentCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
	Version       uint64
	Name          string
	Description   *string
}

type DeleteEnvironmentCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
}

type CreateFlagCommand struct {
	UserId         uint64
	ProjectId      uint64
	EnvironmentId  uint64
	ProjectKey     string
	EnvironmentKey string
	Key            string
	Name           string
	Description    *string
	Type           FlagType
	Enabled        bool
	Tags           []string
	Temporary      *bool
	Rules          []FlagRule
	Rollout        *FlagRollout
	StartsAt       *time.Time
	EndsAt         *time.Time
}

type UpdateFlagCommand struct {
	UserId         uint64
	ProjectId      uint64
	EnvironmentId  uint64
	ProjectKey     string
	EnvironmentKey string
	FlagId         uint64
	Version        uint64
	Name           string
	Description    *string
	Rules          []FlagRule
	Rollout        *FlagRollout
	StartsAt       time.Time
	EndsAt         *time.Time
}

type RestoreFlagVersionCommand struct {
	UserId         uint64
	ProjectId      uint64
	EnvironmentId  uint64
	FlagId         uint64
	Version        uint64
	RestoreVersion uint64
}

type PatchFlagCommand struct {
	UserId         uint64
	ProjectId      uint64
	EnvironmentId  uint64
	ProjectKey     string
	EnvironmentKey string
	FlagId         uint64
	Patch          FlagPatch
}

type ArchiveFlagsCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
	FlagIds       []uint64
}

type UnarchiveFlagsCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
	FlagIds       []uint64
}

type PromoteFlagsCommand struct {
	UserId              uint64
	Access              Access
	EnvironmentId       uint64
	SourceEnvironmentId uint64
	Flags               []FlagPromotion
}

type FlagPromotion struct {
	Key           string
	Version       uint64
	TargetVersion *uint64
}

type DeleteFlagCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
	FlagId        uint64
}

type SetEnvironmentProtectionCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
	Protected     bool
}

type ApproveChangeRequestCommand struct {
	UserId          uint64
	Access          Access
	ChangeRequestId uint64
}

type CloseChangeRequestCommand struct {
	UserId          uint64
	Access          Access
	ChangeRequestId uint64
}

type InviteMemberCommand struct {
	UserId uint64
	Access Access
	Email  string
	RoleId uint64
}

type RevokeInvitationCommand struct {
	UserId       uint64
	ProjectId    uint64
	InvitationId uint64
}

type AcceptInvitationCommand struct {
	UserId uint64
	Name   string
	Email  string
	Token  string
}

type SetMemberRolesCommand struct {
	UserId    uint64
	ProjectId uint64
	MemberId  uint64
	Version   uint64
	RoleIds   []uint64
}

type SetMemberPolicyCommand struct {
	UserId     uint64
	ProjectId  uint64
	ProjectKey string
	MemberId   uint64
	Version    uint64
	Document   PolicyDocument
}

type RemoveMemberPolicyCommand struct {
	UserId    uint64
	ProjectId uint64
	MemberId  uint64
	Version   uint64
}

type RemoveMemberCommand struct {
	UserId    uint64
	ProjectId uint64
	MemberId  uint64
	ByApiKey  bool
}

type LeaveProjectCommand struct {
	UserId     uint64
	ProjectKey string
}

type CreatePolicyCommand struct {
	UserId      uint64
	ProjectId   uint64
	ProjectKey  string
	Name        string
	Description *string
	Document    PolicyDocument
}

type UpdatePolicyCommand struct {
	UserId      uint64
	ProjectId   uint64
	ProjectKey  string
	PolicyId    uint64
	Version     uint64
	Name        string
	Description *string
	Document    PolicyDocument
}

type DeletePolicyCommand struct {
	UserId    uint64
	ProjectId uint64
	PolicyId  uint64
}

type CreateContextAttributeCommand struct {
	UserId        uint64
	ProjectId     uint64
	Path          string
	Type          ContextAttributeType
	Description   *string
	AllowedValues []string
	Identifier    bool
}

type ImportContextAttributesCommand struct {
	UserId    uint64
	ProjectId uint64
	Sample    map[string]any
}

type UpdateContextAttributeCommand struct {
	UserId        uint64
	ProjectId     uint64
	AttributeId   uint64
	Version       uint64
	Type          ContextAttributeType
	Description   *string
	AllowedValues []string
	Identifier    bool
}

type DeleteContextAttributeCommand struct {
	UserId      uint64
	ProjectId   uint64
	AttributeId uint64
}

type CreateRoleCommand struct {
	UserId      uint64
	ProjectId   uint64
	Name        string
	Description *string
	PolicyIds   []uint64
}

type UpdateRoleCommand struct {
	UserId      uint64
	ProjectId   uint64
	RoleId      uint64
	Version     uint64
	Name        string
	Description *string
	PolicyIds   []uint64
}

type DeleteRoleCommand struct {
	UserId    uint64
	ProjectId uint64
	RoleId    uint64
}

type CreateApiKeyCommand struct {
	UserId    uint64
	ProjectId uint64
	Name      string
	ActionIds []uint64
	ExpiresAt *time.Time
}

type RevokeApiKeyCommand struct {
	UserId    uint64
	ProjectId uint64
	ApiKeyId  uint64
}

type CreateUserApiKeyCommand struct {
	UserId    uint64
	Name      string
	ExpiresAt *time.Time
}

type RevokeUserApiKeyCommand struct {
	UserId   uint64
	ApiKeyId uint64
}

type CreateOrganizationCommand struct {
	UserId uint64
	Name   string
}

type UpdateOrganizationCommand struct {
	UserId         uint64
	OrganizationId uint64
	Name           string
}

type DeleteOrganizationCommand struct {
	UserId         uint64
	OrganizationId uint64
}

type SetOrganizationMemberRoleCommand struct {
	UserId         uint64
	OrganizationId uint64
	MemberId       uint64
	Role           OrganizationRole
}

type RemoveOrganizationMemberCommand struct {
	UserId         uint64
	OrganizationId uint64
	MemberId       uint64
}

type LeaveOrganizationCommand struct {
	UserId         uint64
	OrganizationId uint64
}

type InviteOrganizationMemberCommand struct {
	UserId         uint64
	OrganizationId uint64
	Email          string
	Role           OrganizationRole
}

type RevokeOrganizationInvitationCommand struct {
	UserId         uint64
	OrganizationId uint64
	InvitationId   uint64
}

type AcceptOrganizationInvitationCommand struct {
	UserId uint64
	Name   string
	Email  string
	Token  string
}

type CreateRolloutStrategyCommand struct {
	UserId      uint64
	ProjectId   uint64
	Name        string
	Description *string
	Type        RolloutStrategyType
	Config      RolloutConfig
}

type UpdateRolloutStrategyCommand struct {
	UserId      uint64
	ProjectId   uint64
	StrategyId  uint64
	Version     uint64
	Name        string
	Description *string
	Type        RolloutStrategyType
	Config      RolloutConfig
}

type DeleteRolloutStrategyCommand struct {
	UserId     uint64
	ProjectId  uint64
	StrategyId uint64
}

type CreateSegmentCommand struct {
	UserId      uint64
	ProjectId   uint64
	Key         string
	Name        string
	Description *string
	Expression  string
}

type UpdateSegmentCommand struct {
	UserId      uint64
	ProjectId   uint64
	SegmentId   uint64
	Version     uint64
	Name        string
	Description *string
	Expression  string
}

type DeleteSegmentCommand struct {
	UserId    uint64
	ProjectId uint64
	SegmentId uint64
}

type RegisterOAuthClientCommand struct {
	Name                    string
	RedirectUris            []string
	GrantTypes              []string
	ResponseTypes           []string
	TokenEndpointAuthMethod string
}

type AuthorizeOAuthClientCommand struct {
	UserId uint64
	CheckOAuthAuthorizationQuery
}

type ExchangeOAuthCodeCommand struct {
	ClientId     string
	ClientSecret string
	Code         string
	RedirectUri  string
	CodeVerifier string
}

type RefreshOAuthTokensCommand struct {
	ClientId     string
	ClientSecret string
	RefreshToken string
}

type RevokeOAuthGrantCommand struct {
	UserId  uint64
	GrantId uint64
}
