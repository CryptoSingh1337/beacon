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
	auth        *service.AuthDomainService
	totp        *service.TotpDomainService
	audit       *service.AuditDomainService
	apiKeys     *service.ApiKeyDomainService
	userApiKeys *service.UserApiKeyDomainService
	oauth       *service.OAuthDomainService
	transactor  port.Transactor
	tokens      port.TokenIssuer
	verifier    port.IdentityVerifier
	mailer      port.Mailer
	tasks       port.TaskExecutor
}

func NewAuthApplicationService(auth *service.AuthDomainService, totp *service.TotpDomainService, audit *service.AuditDomainService, apiKeys *service.ApiKeyDomainService, userApiKeys *service.UserApiKeyDomainService, oauth *service.OAuthDomainService, transactor port.Transactor, tokens port.TokenIssuer, verifier port.IdentityVerifier, mailer port.Mailer, tasks port.TaskExecutor) *AuthApplicationService {
	return &AuthApplicationService{auth: auth, totp: totp, audit: audit, apiKeys: apiKeys, userApiKeys: userApiKeys, oauth: oauth, transactor: transactor, tokens: tokens, verifier: verifier, mailer: mailer, tasks: tasks}
}

func (s *AuthApplicationService) SignUp(ctx context.Context, command domain.SignUpCommand) (domain.User, error) {
	user, err := s.auth.NewUser(command)
	if err != nil {
		return domain.User{}, err
	}
	err = s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var organization domain.Organization
		user, organization, err = s.auth.Register(ctx, user)
		if err != nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, organization.Id, domain.AuditOrganizationCreated, organization.Id, organization.Name, user.Id)
	})
	if err != nil {
		return domain.User{}, err
	}
	slog.InfoContext(ctx, "Signed up", "user_id", user.Id)
	s.sendVerificationEmail(ctx, user)
	return user, nil
}

func (s *AuthApplicationService) SignIn(ctx context.Context, query domain.SignInQuery) (domain.SignInResult, error) {
	user, err := s.auth.Authenticate(ctx, query.Email, query.Password, query.Ip)
	if errors.Is(err, domain.ErrEmailNotVerified) {
		s.sendVerificationEmail(ctx, user)
		return domain.SignInResult{}, fmt.Errorf("%w: check your inbox for the verification link", err)
	}
	if err != nil {
		return domain.SignInResult{}, err
	}
	return s.startSession(ctx, user, "password")
}

func (s *AuthApplicationService) SignInWithGoogle(ctx context.Context, command domain.GoogleSignInCommand) (domain.SignInResult, error) {
	external, err := s.verifier.Verify(ctx, command.IdToken)
	if err != nil {
		return domain.SignInResult{}, err
	}
	user, err := s.resolveExternalIdentity(ctx, external)
	if errors.Is(err, domain.ErrAccountChanged) {
		slog.InfoContext(ctx, "Retrying Google sign-in after a concurrent change to the account")
		user, err = s.resolveExternalIdentity(ctx, external)
	}
	if err != nil {
		return domain.SignInResult{}, err
	}
	return s.startSession(ctx, user, "google")
}

func (s *AuthApplicationService) resolveExternalIdentity(ctx context.Context, external domain.ExternalIdentity) (domain.User, error) {
	var user domain.User
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var organization *domain.Organization
		var err error
		user, organization, err = s.auth.ResolveExternalIdentity(ctx, external)
		if err != nil || organization == nil {
			return err
		}
		return s.audit.RecordOrganizationEvent(ctx, organization.Id, domain.AuditOrganizationCreated, organization.Id, organization.Name, user.Id)
	})
	return user, err
}

func (s *AuthApplicationService) SignInWithCode(ctx context.Context, command domain.SignInWithCodeCommand) (string, string, error) {
	userId, version, err := s.tokens.ParseMfaToken(command.MfaToken)
	if err != nil {
		return "", "", err
	}
	user, err := s.tokenUser(ctx, s.auth.GetActiveUser, userId, version)
	if err != nil {
		return "", "", err
	}
	recovery, err := s.totp.VerifyCode(ctx, user.Id, command.Code)
	if errors.Is(err, domain.ErrTotpDisabled) {
		return "", "", fmt.Errorf("%w: TOTP was turned off, sign in again", domain.ErrInvalidToken)
	}
	if err != nil {
		return "", "", err
	}
	slog.InfoContext(ctx, "Signed in", "user_id", user.Id, "method", codeMethod(recovery))
	return s.tokens.Issue(user.Id, user.Version)
}

func (s *AuthApplicationService) startSession(ctx context.Context, user domain.User, method string) (domain.SignInResult, error) {
	enabled, err := s.totp.Enabled(ctx, user.Id)
	if err != nil {
		return domain.SignInResult{}, err
	}
	if enabled {
		token, err := s.tokens.IssueMfaToken(user.Id, user.Version)
		if err != nil {
			return domain.SignInResult{}, err
		}
		slog.InfoContext(ctx, "Sign-in needs a code", "user_id", user.Id, "method", method)
		return domain.SignInResult{MfaToken: token}, nil
	}
	access, refresh, err := s.tokens.Issue(user.Id, user.Version)
	if err != nil {
		return domain.SignInResult{}, err
	}
	slog.InfoContext(ctx, "Signed in", "user_id", user.Id, "method", method)
	return domain.SignInResult{AccessToken: access, RefreshToken: refresh}, nil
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

func (s *AuthApplicationService) VerifyApiKey(ctx context.Context, query domain.VerifyApiKeyQuery) (domain.AuthenticatedApiKey, error) {
	return s.apiKeys.Authenticate(ctx, query.Key)
}

func (s *AuthApplicationService) VerifyUserApiKey(ctx context.Context, query domain.VerifyApiKeyQuery) (domain.User, domain.UserApiKey, error) {
	apiKey, err := s.userApiKeys.Authenticate(ctx, query.Key)
	if err != nil {
		return domain.User{}, domain.UserApiKey{}, err
	}
	user, err := s.auth.GetActiveUser(ctx, apiKey.UserId)
	if err != nil {
		return domain.User{}, domain.UserApiKey{}, err
	}
	return user, apiKey, nil
}

func (s *AuthApplicationService) VerifyOAuthToken(ctx context.Context, query domain.VerifyOAuthTokenQuery) (domain.User, domain.OAuthGrant, error) {
	grant, err := s.oauth.Authenticate(ctx, query.Token)
	if err != nil {
		return domain.User{}, domain.OAuthGrant{}, err
	}
	user, err := s.auth.GetActiveUser(ctx, grant.UserId)
	if err != nil {
		return domain.User{}, domain.OAuthGrant{}, err
	}
	return user, grant, nil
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
	user, err := s.auth.FindAccount(ctx, command.Email)
	if errors.Is(err, domain.ErrNotFound) {
		slog.InfoContext(ctx, "No account for password reset request")
		return nil
	}
	if err != nil {
		return err
	}
	err = s.tasks.Submit(ctx, func(ctx context.Context) {
		if err := s.sendPasswordResetEmail(ctx, user); err != nil {
			slog.ErrorContext(ctx, "Failed to send password reset email", "user_id", user.Id, "error", err)
		}
	})
	if err != nil {
		slog.ErrorContext(ctx, "Failed to queue password reset email", "user_id", user.Id, "error", err)
	}
	return nil
}

func (s *AuthApplicationService) sendPasswordResetEmail(ctx context.Context, user domain.User) error {
	due, err := s.auth.ClaimPasswordResetEmail(ctx, user.Id)
	if err != nil {
		return err
	}
	if !due {
		slog.InfoContext(ctx, "Password reset email not due", "user_id", user.Id)
		return nil
	}
	token, err := s.tokens.IssuePasswordResetToken(user.Id, user.Version)
	if err != nil {
		return err
	}
	if err := s.mailer.SendPasswordResetEmail(ctx, user, token); err != nil {
		return err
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
	sendUserEmail(ctx, user, s.mailer.SendPasswordChangedEmail, "password changed")
	return user, nil
}

func (s *AuthApplicationService) ChangePassword(ctx context.Context, command domain.ChangePasswordCommand) (string, string, error) {
	user, err := s.auth.ConfirmPassword(ctx, command.Email, command.CurrentPassword, command.Ip)
	if err != nil {
		return "", "", err
	}
	user, err = s.auth.SetPassword(ctx, user, command.NewPassword)
	if err != nil {
		return "", "", err
	}
	slog.InfoContext(ctx, "Changed password")
	sendUserEmail(ctx, user, s.mailer.SendPasswordChangedEmail, "password changed")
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

func sendUserEmail(ctx context.Context, user domain.User, send func(context.Context, domain.User) error, name string) {
	if err := send(ctx, user); err != nil {
		slog.ErrorContext(ctx, "Failed to send "+name+" email", "user_id", user.Id, "error", err)
		return
	}
	slog.InfoContext(ctx, "Sent "+name+" email", "user_id", user.Id)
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
	due, err := s.auth.ClaimVerificationEmail(ctx, user, s.tokens.VerificationTokenLifetime())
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
	return nil
}
