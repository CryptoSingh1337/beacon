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
