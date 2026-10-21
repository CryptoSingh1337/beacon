package port

import (
	"context"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane/internal/core/domain"
)

type Repositories struct {
	UserRepository         UserRepository
	UserIdentityRepository UserIdentityRepository
	UserMetadataRepository UserMetadataRepository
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
	UpdatePassword(ctx context.Context, user domain.User) (domain.User, error)
	IncrementVersion(ctx context.Context, id uint64, updatedAt time.Time) (domain.User, error)
}

type UserIdentityRepository interface {
	FindByProviderSubject(ctx context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error)
	Create(ctx context.Context, identity domain.UserIdentity) (domain.UserIdentity, error)
}

type UserMetadataRepository interface {
	FindByKey(ctx context.Context, userId uint64, key string) (domain.UserMetadata, error)
	Upsert(ctx context.Context, metadata domain.UserMetadata) (domain.UserMetadata, error)
	Increment(ctx context.Context, userId uint64, key string, now time.Time, resetBefore time.Time) (domain.UserMetadata, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash string, password string) error
}

type TokenIssuer interface {
	Issue(userId uint64, version uint64) (string, string, error)
	ParseAccessToken(token string) (uint64, uint64, error)
	ParseRefreshToken(token string) (uint64, uint64, error)
	IssueVerificationToken(email string) (string, time.Time, error)
	ParseVerificationToken(token string) (string, error)
	IssuePasswordResetToken(userId uint64, version uint64) (string, error)
	ParsePasswordResetToken(token string) (uint64, uint64, error)
}

type IdentityVerifier interface {
	Verify(ctx context.Context, idToken string) (domain.ExternalIdentity, error)
}

type Mailer interface {
	SendVerificationEmail(ctx context.Context, user domain.User, token string) error
	SendPasswordResetEmail(ctx context.Context, user domain.User, token string) error
	SendPasswordChangedEmail(ctx context.Context, user domain.User) error
}
