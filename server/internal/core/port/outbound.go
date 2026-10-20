package port

import (
	"context"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

type Repositories struct {
	UserRepository         UserRepository
	UserIdentityRepository UserIdentityRepository
}

type EvaluationEngine interface {
	Evaluate(ctx context.Context, rule string, data map[string]any) (bool, error)
}

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	FindById(ctx context.Context, id uint64) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Update(ctx context.Context, user domain.User) (domain.User, error)
}

type UserIdentityRepository interface {
	FindByProviderSubject(ctx context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error)
	Create(ctx context.Context, identity domain.UserIdentity) (domain.UserIdentity, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type TokenIssuer interface {
	Issue(userId uint64) (string, string, error)
	ParseAccessToken(token string) (uint64, error)
	ParseRefreshToken(token string) (uint64, error)
}

type IdentityVerifier interface {
	Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error)
}
