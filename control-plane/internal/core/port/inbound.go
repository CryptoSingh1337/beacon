package port

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/domain"
)

type Services struct {
	EvaluatorService EvaluatorService
	AuthService      AuthService
}

type EvaluatorService interface {
	Evaluate(ctx context.Context, query domain.EvaluateQuery) (bool, error)
}

type AuthService interface {
	SignIn(ctx context.Context, query domain.SignInQuery) (string, string, error)
	SignUp(ctx context.Context, command domain.SignUpCommand) (domain.User, error)
	SignInWithGoogle(ctx context.Context, command domain.GoogleSignInCommand) (string, string, error)
	RefreshToken(ctx context.Context, query domain.RefreshTokenQuery) (string, string, error)
	VerifyAccessToken(ctx context.Context, query domain.VerifyAccessTokenQuery) (domain.User, error)
	VerifyEmail(ctx context.Context, command domain.VerifyEmailCommand) (domain.User, error)
	ForgotPassword(ctx context.Context, command domain.ForgotPasswordCommand) error
	ResetPassword(ctx context.Context, command domain.ResetPasswordCommand) (domain.User, error)
	ChangePassword(ctx context.Context, command domain.ChangePasswordCommand) (string, string, error)
	SignOutAll(ctx context.Context, command domain.SignOutAllCommand) error
}
