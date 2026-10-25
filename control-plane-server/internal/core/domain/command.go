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
}

type SignOutAllCommand struct {
	UserId uint64
}

type CreateProjectCommand struct {
	UserId      uint64
	Name        string
	Description *string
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
	Name          string
	Description   *string
}

type DeleteEnvironmentCommand struct {
	UserId        uint64
	ProjectId     uint64
	EnvironmentId uint64
}

type CreateFlagCommand struct {
	UserId        uint64
	EnvironmentId uint64
	Key           string
	Name          string
	Description   *string
	Type          FlagType
	Enabled       bool
	Expression    *string
	Value         string
	StartsAt      *time.Time
	EndsAt        *time.Time
}

type UpdateFlagCommand struct {
	UserId        uint64
	EnvironmentId uint64
	FlagId        uint64
	Version       uint64
	Name          string
	Description   *string
	Enabled       bool
	Expression    *string
	Value         string
	StartsAt      time.Time
	EndsAt        *time.Time
}

type DeleteFlagCommand struct {
	UserId        uint64
	EnvironmentId uint64
	FlagId        uint64
}

type InviteMemberCommand struct {
	UserId    uint64
	ProjectId uint64
	Email     string
	Role      string
}

type RevokeInvitationCommand struct {
	UserId       uint64
	ProjectId    uint64
	InvitationId uint64
}

type AcceptInvitationCommand struct {
	UserId uint64
	Email  string
	Token  string
}

type UpdateMemberRoleCommand struct {
	UserId    uint64
	ProjectId uint64
	MemberId  uint64
	Role      string
}

type RemoveMemberCommand struct {
	UserId    uint64
	ProjectId uint64
	MemberId  uint64
}

type AddMemberPermissionsCommand struct {
	UserId    uint64
	ProjectId uint64
	MemberId  uint64
	Overrides []PermissionOverride
}

type RemoveMemberPermissionsCommand struct {
	UserId        uint64
	ProjectId     uint64
	MemberId      uint64
	PermissionIds []uint64
}

type SetMemberEnvironmentRoleCommand struct {
	UserId        uint64
	ProjectId     uint64
	MemberId      uint64
	EnvironmentId uint64
	Role          string
}

type RemoveMemberEnvironmentRoleCommand struct {
	UserId        uint64
	ProjectId     uint64
	MemberId      uint64
	EnvironmentId uint64
}

type AddMemberEnvironmentPermissionsCommand struct {
	UserId        uint64
	ProjectId     uint64
	MemberId      uint64
	EnvironmentId uint64
	Overrides     []PermissionOverride
}

type RemoveMemberEnvironmentPermissionsCommand struct {
	UserId        uint64
	ProjectId     uint64
	MemberId      uint64
	EnvironmentId uint64
	PermissionIds []uint64
}

type CreateApiKeyCommand struct {
	UserId        uint64
	ProjectId     uint64
	Name          string
	PermissionIds []uint64
	ExpiresAt     *time.Time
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
