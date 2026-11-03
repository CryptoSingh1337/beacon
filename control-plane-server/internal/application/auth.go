package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type AuthApplicationService struct {
	auth       *service.AuthDomainService
	transactor port.Transactor
	tokens     port.TokenIssuer
	verifier   port.IdentityVerifier
	mailer     port.Mailer
}

func NewAuthApplicationService(auth *service.AuthDomainService, transactor port.Transactor, tokens port.TokenIssuer, verifier port.IdentityVerifier, mailer port.Mailer) *AuthApplicationService {
	return &AuthApplicationService{auth: auth, transactor: transactor, tokens: tokens, verifier: verifier, mailer: mailer}
}

func (s *AuthApplicationService) SignUp(ctx context.Context, command domain.SignUpCommand) (domain.User, error) {
	user, err := s.auth.NewUser(command)
	if err != nil {
		return domain.User{}, err
	}
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		user, err = s.auth.Register(ctx, user)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	slog.InfoContext(ctx, "Signed up", "user_id", user.Id)
	s.sendVerificationEmail(ctx, user)
	return user, nil
}

func (s *AuthApplicationService) SignIn(ctx context.Context, query domain.SignInQuery) (string, string, error) {
	user, err := s.auth.Authenticate(ctx, query.Email, query.Password)
	if errors.Is(err, domain.ErrEmailNotVerified) {
		s.sendVerificationEmail(ctx, user)
		return "", "", fmt.Errorf("%w: check your inbox for the verification link", err)
	}
	if err != nil {
		return "", "", err
	}
	slog.InfoContext(ctx, "Signed in", "user_id", user.Id, "method", "password")
	return s.tokens.Issue(user.Id, user.Version)
}

func (s *AuthApplicationService) SignInWithGoogle(ctx context.Context, command domain.GoogleSignInCommand) (string, string, error) {
	external, err := s.verifier.Verify(ctx, command.IdToken)
	if err != nil {
		return "", "", err
	}
	var user domain.User
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		user, err = s.auth.ResolveExternalIdentity(ctx, external)
		return err
	})
	if err != nil {
		return "", "", err
	}
	slog.InfoContext(ctx, "Signed in", "user_id", user.Id, "method", "google")
	return s.tokens.Issue(user.Id, user.Version)
}

func (s *AuthApplicationService) RefreshToken(ctx context.Context, query domain.RefreshTokenQuery) (string, string, error) {
	userId, version, err := s.tokens.ParseRefreshToken(query.RefreshToken)
	if err != nil {
		return "", "", err
	}
	user, err := s.tokenUser(ctx, s.auth.GetActiveUser, userId, version)
	if err != nil {
		return "", "", err
	}
	slog.DebugContext(ctx, "Refreshed tokens", "user_id", user.Id)
	return s.tokens.Issue(user.Id, user.Version)
}

func (s *AuthApplicationService) VerifyAccessToken(ctx context.Context, query domain.VerifyAccessTokenQuery) (domain.User, error) {
	userId, version, err := s.tokens.ParseAccessToken(query.AccessToken)
	if err != nil {
		return domain.User{}, err
	}
	return s.tokenUser(ctx, s.auth.GetActiveUser, userId, version)
}

func (s *AuthApplicationService) VerifyEmail(ctx context.Context, command domain.VerifyEmailCommand) (domain.User, error) {
	email, err := s.tokens.ParseVerificationToken(command.Token)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.auth.VerifyEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	slog.InfoContext(ctx, "Verified email", "user_id", user.Id)
	return user, nil
}

func (s *AuthApplicationService) ForgotPassword(ctx context.Context, command domain.ForgotPasswordCommand) error {
	user, err := s.auth.FindPasswordAccount(ctx, command.Email)
	if errors.Is(err, domain.ErrNotFound) {
		slog.InfoContext(ctx, "No password account for password reset request")
		return nil
	}
	if err != nil {
		return err
	}
	token, err := s.tokens.IssuePasswordResetToken(user.Id, user.Version)
	if err != nil {
		return err
	}
	if err := s.mailer.SendPasswordResetEmail(ctx, user, token); err != nil {
		slog.ErrorContext(ctx, "Failed to send password reset email", "user_id", user.Id, "error", err)
		return nil
	}
	slog.InfoContext(ctx, "Sent password reset email", "user_id", user.Id)
	return nil
}

func (s *AuthApplicationService) ResetPassword(ctx context.Context, command domain.ResetPasswordCommand) (domain.User, error) {
	userId, version, err := s.tokens.ParsePasswordResetToken(command.Token)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.tokenUser(ctx, s.auth.FindTokenUser, userId, version)
	if err != nil {
		return domain.User{}, err
	}
	user, err = s.auth.ResetPassword(ctx, user, command.Password)
	if err != nil {
		return domain.User{}, err
	}
	slog.InfoContext(ctx, "Reset password", "user_id", user.Id)
	s.sendPasswordChangedEmail(ctx, user)
	return user, nil
}

func (s *AuthApplicationService) ChangePassword(ctx context.Context, command domain.ChangePasswordCommand) (string, string, error) {
	user, err := s.auth.Authenticate(ctx, command.Email, command.CurrentPassword)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		return "", "", fmt.Errorf("%w: current password is incorrect", domain.ErrInvalidInput)
	}
	if err != nil {
		return "", "", err
	}
	user, err = s.auth.SetPassword(ctx, user, command.NewPassword)
	if err != nil {
		return "", "", err
	}
	slog.InfoContext(ctx, "Changed password")
	s.sendPasswordChangedEmail(ctx, user)
	return s.tokens.Issue(user.Id, user.Version)
}

func (s *AuthApplicationService) SignOutAll(ctx context.Context, command domain.SignOutAllCommand) error {
	if err := s.auth.RevokeSessions(ctx, command.UserId); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Signed out every session")
	return nil
}

func (s *AuthApplicationService) UpdateProfile(ctx context.Context, command domain.UpdateProfileCommand) (domain.User, error) {
	user, err := s.auth.UpdateProfile(ctx, command)
	if err != nil {
		return domain.User{}, err
	}
	slog.InfoContext(ctx, "Updated profile")
	return user, nil
}

func (s *AuthApplicationService) sendPasswordChangedEmail(ctx context.Context, user domain.User) {
	if err := s.mailer.SendPasswordChangedEmail(ctx, user); err != nil {
		slog.ErrorContext(ctx, "Failed to send password changed email", "user_id", user.Id, "error", err)
		return
	}
	slog.InfoContext(ctx, "Sent password changed email", "user_id", user.Id)
}

func (s *AuthApplicationService) tokenUser(ctx context.Context, find func(context.Context, uint64) (domain.User, error), userId uint64, version uint64) (domain.User, error) {
	user, err := find(ctx, userId)
	if err != nil {
		return domain.User{}, err
	}
	if user.Version != version {
		return domain.User{}, fmt.Errorf("%w: token was revoked", domain.ErrInvalidToken)
	}
	return user, nil
}

func (s *AuthApplicationService) sendVerificationEmail(ctx context.Context, user domain.User) {
	if err := s.deliverVerificationEmail(ctx, user); err != nil {
		slog.ErrorContext(ctx, "Failed to send verification email", "user_id", user.Id, "error", err)
	}
}

func (s *AuthApplicationService) deliverVerificationEmail(ctx context.Context, user domain.User) error {
	due, err := s.auth.VerificationEmailDue(ctx, user)
	if err != nil {
		return err
	}
	if !due {
		slog.InfoContext(ctx, "Verification email not due", "user_id", user.Id)
		return nil
	}
	token, expiresAt, err := s.tokens.IssueVerificationToken(user.Email)
	if err != nil {
		return err
	}
	if err := s.mailer.SendVerificationEmail(ctx, user, token); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Sent verification email", "user_id", user.Id, "expires_at", expiresAt)
	return s.auth.RecordVerificationEmail(ctx, user.Id, expiresAt)
}
