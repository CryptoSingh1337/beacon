package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/server/internal/core/service"
)

type AuthApplicationService struct {
	auth       *service.AuthDomainService
	transactor port.Transactor
	tokens     port.TokenIssuer
	verifier   port.IdentityVerifier
}

func NewAuthApplicationService(auth *service.AuthDomainService, transactor port.Transactor, tokens port.TokenIssuer, verifier port.IdentityVerifier) *AuthApplicationService {
	return &AuthApplicationService{auth: auth, transactor: transactor, tokens: tokens, verifier: verifier}
}

func (s *AuthApplicationService) SignUp(ctx context.Context, command domain.SignUpCommand) (domain.User, error) {
	return s.auth.Register(ctx, command)
}

func (s *AuthApplicationService) SignIn(ctx context.Context, query domain.SignInQuery) (string, string, error) {
	user, err := s.auth.Authenticate(ctx, query.Email, query.Password)
	if err != nil {
		return "", "", err
	}
	return s.tokens.Issue(user.Id)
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
	return s.tokens.Issue(user.Id)
}

func (s *AuthApplicationService) RefreshToken(ctx context.Context, query domain.RefreshTokenQuery) (string, string, error) {
	userId, err := s.tokens.ParseRefreshToken(query.RefreshToken)
	if err != nil {
		return "", "", err
	}
	user, err := s.auth.GetActiveUser(ctx, userId)
	if err != nil {
		return "", "", err
	}
	return s.tokens.Issue(user.Id)
}

func (s *AuthApplicationService) VerifyAccessToken(ctx context.Context, query domain.VerifyAccessTokenQuery) (domain.User, error) {
	userId, err := s.tokens.ParseAccessToken(query.AccessToken)
	if err != nil {
		return domain.User{}, err
	}
	return s.auth.GetActiveUser(ctx, userId)
}

func (s *AuthApplicationService) CurrentUser(ctx context.Context, query domain.CurrentUserQuery) (domain.User, error) {
	return s.auth.GetActiveUser(ctx, query.UserId)
}
