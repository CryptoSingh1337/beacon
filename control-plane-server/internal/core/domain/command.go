package domain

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
