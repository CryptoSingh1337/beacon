package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/util"
)

const (
	minPasswordLength        = 8
	maxPasswordLength        = 20
	maxPasswordBytes         = 72
	maxEmailLength           = 255
	maxImageLength           = 2048
	maxIpSignInAttempts      = 5
	maxAccountSignInAttempts = 20
	signInLockDuration       = 15 * time.Minute

	passwordResetEmailInterval = 5 * time.Minute
)

type AuthDomainService struct {
	users         port.UserRepository
	identities    port.UserIdentityRepository
	metadata      port.UserMetadataRepository
	organizations port.OrganizationRepository
	hasher        port.PasswordHasher
	dummyHash     func() (string, error)
	now           func() time.Time
}

func NewAuthDomainService(users port.UserRepository, identities port.UserIdentityRepository, metadata port.UserMetadataRepository, organizations port.OrganizationRepository, hasher port.PasswordHasher) *AuthDomainService {
	return &AuthDomainService{
		users:         users,
		identities:    identities,
		metadata:      metadata,
		organizations: organizations,
		hasher:        hasher,
		dummyHash: sync.OnceValues(func() (string, error) {
			return hasher.Hash("beacon-dummy-password")
		}),
		now: time.Now,
	}
}

func (s *AuthDomainService) NewUser(command domain.SignUpCommand) (domain.User, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.User{}, err
	}
	email, err := normalizeEmail(command.Email)
	if err != nil {
		return domain.User{}, err
	}
	if err := validatePassword(command.Password); err != nil {
		return domain.User{}, err
	}
	hash, err := s.hasher.Hash(command.Password)
	if err != nil {
		return domain.User{}, err
	}
	now := s.now()
	return domain.User{
		Name:              name,
		Email:             email,
		Image:             generatedImage(name),
		Password:          &hash,
		PasswordChangedAt: &now,
		CreatedAt:         now,
	}, nil
}

func (s *AuthDomainService) Register(ctx context.Context, user domain.User) (domain.User, domain.Organization, error) {
	return s.createUser(ctx, user)
}

func (s *AuthDomainService) Authenticate(ctx context.Context, email string, password string, ip string) (domain.User, error) {
	user, err := s.FindPasswordAccount(ctx, email)
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrInvalidInput) {
		if hash, err := s.dummyHash(); err == nil {
			_ = s.hasher.Compare(hash, password)
		}
		return domain.User{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.User{}, err
	}
	ipAttempts, accountAttempts, err := s.countSignInAttempt(ctx, user, ip)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.hasher.Compare(*user.Password, password); err != nil {
		slog.InfoContext(ctx, "Sign-in failed: wrong password", "user_id", user.Id, "ip_attempts", ipAttempts, "account_attempts", accountAttempts)
		return domain.User{}, err
	}
	now := s.now()
	for _, key := range []string{signInIpKey(ip), domain.FailedSignInAttempts} {
		if err := resetAttempts(ctx, s.metadata, user.Id, key, now); err != nil {
			return domain.User{}, err
		}
	}
	if err := s.checkAccess(user); err != nil {
		slog.InfoContext(ctx, "Sign-in refused", "user_id", user.Id, "error", err)
		return user, err
	}
	return user, nil
}

func (s *AuthDomainService) ConfirmPassword(ctx context.Context, email string, password string, ip string) (domain.User, error) {
	user, err := s.Authenticate(ctx, email, password, ip)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		return domain.User{}, fmt.Errorf("%w: current password is incorrect", domain.ErrInvalidInput)
	}
	return user, err
}

func (s *AuthDomainService) ResolveExternalIdentity(ctx context.Context, external domain.ExternalIdentity) (domain.User, *domain.Organization, error) {
	if !external.EmailVerified {
		return domain.User{}, nil, domain.ErrEmailNotVerified
	}
	user, organization, err := s.findOrCreateByIdentity(ctx, external)
	if err != nil {
		return domain.User{}, nil, err
	}
	if err := s.checkAccess(user); err != nil {
		return domain.User{}, nil, err
	}
	return user, organization, nil
}

func (s *AuthDomainService) GetActiveUser(ctx context.Context, id uint64) (domain.User, error) {
	user, err := s.FindTokenUser(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.checkAccess(user); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (s *AuthDomainService) FindTokenUser(ctx context.Context, id uint64) (domain.User, error) {
	user, err := s.users.FindById(ctx, id)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && user.IsDeleted) {
		return domain.User{}, fmt.Errorf("%w: user no longer exists", domain.ErrInvalidToken)
	}
	return user, err
}

func (s *AuthDomainService) FindAccount(ctx context.Context, email string) (domain.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.users.FindByEmail(ctx, email)
	if err == nil && user.IsDeleted {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func (s *AuthDomainService) FindPasswordAccount(ctx context.Context, email string) (domain.User, error) {
	user, err := s.FindAccount(ctx, email)
	if err == nil && user.Password == nil {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func (s *AuthDomainService) ResetPassword(ctx context.Context, user domain.User, password string) (domain.User, error) {
	if user.EmailVerifiedAt == nil {
		now := s.now()
		user.EmailVerifiedAt = &now
	}
	return s.SetPassword(ctx, user, password)
}

func (s *AuthDomainService) SetPassword(ctx context.Context, user domain.User, password string) (domain.User, error) {
	if err := validatePassword(password); err != nil {
		return domain.User{}, err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return domain.User{}, err
	}
	now := s.now()
	user.Password = &hash
	user.PasswordChangedAt = &now
	updated, err := s.users.UpdatePassword(ctx, user)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, fmt.Errorf("%w: password was already changed", domain.ErrInvalidToken)
	}
	return updated, err
}

func (s *AuthDomainService) RevokeSessions(ctx context.Context, userId uint64) error {
	_, err := s.users.IncrementVersion(ctx, userId)
	return err
}

func (s *AuthDomainService) DeleteUser(ctx context.Context, userId uint64) (domain.User, error) {
	if err := s.identities.DeleteByUser(ctx, userId); err != nil {
		return domain.User{}, err
	}
	return s.users.Delete(ctx, userId)
}

func (s *AuthDomainService) UpdateProfile(ctx context.Context, command domain.UpdateProfileCommand) (domain.User, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.User{}, err
	}
	image := strings.TrimSpace(command.Image)
	if image == "" || image == generatedImage(command.CurrentName) {
		image = generatedImage(name)
	} else if err := validateImage(image); err != nil {
		return domain.User{}, err
	}
	return s.users.UpdateProfile(ctx, domain.User{Id: command.UserId, Name: name, Image: image})
}

func (s *AuthDomainService) ClaimVerificationEmail(ctx context.Context, user domain.User, lifetime time.Duration) (bool, error) {
	if user.EmailVerifiedAt != nil {
		return false, nil
	}
	now := s.now()
	return claimEmail(ctx, s.metadata, domain.UserMetadata{
		UserId:    user.Id,
		Key:       domain.EmailVerificationExpiresAt,
		Value:     now.Add(lifetime).UTC().Format(time.RFC3339),
		CreatedAt: now,
		UpdatedAt: &now,
	}, now.Add(-lifetime))
}

func (s *AuthDomainService) ClaimPasswordResetEmail(ctx context.Context, userId uint64) (bool, error) {
	now := s.now()
	return claimEmail(ctx, s.metadata, domain.UserMetadata{
		UserId:    userId,
		Key:       domain.PasswordResetEmailSentAt,
		Value:     now.UTC().Format(time.RFC3339),
		CreatedAt: now,
		UpdatedAt: &now,
	}, now.Add(-passwordResetEmailInterval))
}

func claimEmail(ctx context.Context, metadata port.UserMetadataRepository, claim domain.UserMetadata, lastSentBefore time.Time) (bool, error) {
	_, err := metadata.UpsertIfUpdatedBefore(ctx, claim, lastSentBefore)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *AuthDomainService) VerifyEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, fmt.Errorf("%w: no user has this email", domain.ErrInvalidToken)
	}
	if err != nil || user.EmailVerifiedAt != nil {
		return user, err
	}
	verified, err := s.users.MarkEmailVerified(ctx, user.Id, s.now())
	if errors.Is(err, domain.ErrNotFound) {
		return s.users.FindById(ctx, user.Id)
	}
	return verified, err
}

func (s *AuthDomainService) findOrCreateByIdentity(ctx context.Context, external domain.ExternalIdentity) (domain.User, *domain.Organization, error) {
	identity, err := s.identities.FindByProviderSubject(ctx, external.Provider, external.Subject)
	if err == nil {
		user, err := s.users.FindById(ctx, identity.UserId)
		return user, nil, err
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, nil, err
	}
	email, err := normalizeEmail(external.Email)
	if err != nil {
		return domain.User{}, nil, err
	}
	now := s.now()
	var organization *domain.Organization
	user, err := s.users.FindByEmail(ctx, email)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		name := strings.TrimSpace(external.Name)
		if name == "" {
			name, _, _ = strings.Cut(email, "@")
		}
		var created domain.Organization
		user, created, err = s.createUser(ctx, domain.User{
			Name:            name,
			Email:           email,
			Image:           external.Picture,
			EmailVerifiedAt: &now,
			CreatedAt:       now,
		})
		if errors.Is(err, domain.ErrEmailTaken) {
			err = domain.ErrAccountChanged
		}
		if err == nil {
			organization = &created
			slog.InfoContext(ctx, "Creating user from Google identity", "user_id", user.Id)
		}
	case err == nil && user.EmailVerifiedAt == nil:
		user.Password = nil
		user.EmailVerifiedAt = &now
		user, err = s.users.UpdatePassword(ctx, user)
		if errors.Is(err, domain.ErrNotFound) {
			err = domain.ErrAccountChanged
		}
		if err == nil {
			slog.WarnContext(ctx, "Linking Google identity to an unverified account and removing its password", "user_id", user.Id)
		}
	}
	if err != nil {
		return domain.User{}, nil, err
	}
	_, err = s.identities.Create(ctx, domain.UserIdentity{
		UserId:          user.Id,
		Provider:        external.Provider,
		ProviderSubject: external.Subject,
		CreatedAt:       now,
	})
	if errors.Is(err, domain.ErrIdentityLinked) {
		err = domain.ErrAccountChanged
	}
	if err != nil {
		return domain.User{}, nil, err
	}
	slog.InfoContext(ctx, "Linking Google identity", "user_id", user.Id, "provider", external.Provider)
	return user, organization, nil
}

func (s *AuthDomainService) createUser(ctx context.Context, user domain.User) (domain.User, domain.Organization, error) {
	user, err := s.users.Create(ctx, user)
	if err != nil {
		return domain.User{}, domain.Organization{}, err
	}
	organization, err := createOrganization(ctx, s.organizations, user.Name, user.Id, user.CreatedAt)
	if err != nil {
		return domain.User{}, domain.Organization{}, err
	}
	return user, organization, nil
}

func (s *AuthDomainService) countSignInAttempt(ctx context.Context, user domain.User, ip string) (int, int, error) {
	now := s.now()
	resetBefore := now.Add(-signInLockDuration)
	if user.PasswordChangedAt != nil && user.PasswordChangedAt.After(resetBefore) {
		resetBefore = *user.PasswordChangedAt
	}
	blocked, err := attemptsReached(ctx, s.metadata, user.Id, domain.FailedSignInAttempts, resetBefore, maxAccountSignInAttempts)
	if err != nil {
		return 0, 0, err
	}
	if blocked {
		slog.WarnContext(ctx, "Sign-in blocked: too many failed attempts on the account", "user_id", user.Id)
		return 0, 0, domain.ErrTooManyAttempts
	}
	ipAttempts, err := incrementAttempts(ctx, s.metadata, user.Id, signInIpKey(ip), now, resetBefore, maxIpSignInAttempts)
	if errors.Is(err, domain.ErrNotFound) {
		slog.WarnContext(ctx, "Sign-in blocked: too many failed attempts from this IP", "user_id", user.Id)
		return 0, 0, domain.ErrTooManyAttempts
	}
	if err != nil {
		return 0, 0, err
	}
	accountAttempts, err := incrementAttempts(ctx, s.metadata, user.Id, domain.FailedSignInAttempts, now, resetBefore, maxAccountSignInAttempts)
	if errors.Is(err, domain.ErrNotFound) {
		slog.WarnContext(ctx, "Sign-in blocked: too many failed attempts on the account", "user_id", user.Id)
		return 0, 0, domain.ErrTooManyAttempts
	}
	if err != nil {
		return 0, 0, err
	}
	return ipAttempts, accountAttempts, nil
}

func signInIpKey(ip string) string {
	return domain.FailedSignInAttempts + ":" + util.ClientNetwork(ip)
}

func attemptsReached(ctx context.Context, metadata port.UserMetadataRepository, userId uint64, key string, resetBefore time.Time, limit int) (bool, error) {
	row, err := metadata.FindByKey(ctx, userId, key)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if row.UpdatedAt == nil || row.UpdatedAt.Before(resetBefore) {
		return false, nil
	}
	attempts, err := strconv.Atoi(row.Value)
	return attempts >= limit, err
}

func incrementAttempts(ctx context.Context, metadata port.UserMetadataRepository, userId uint64, key string, now time.Time, resetBefore time.Time, limit int) (int, error) {
	row, err := metadata.Increment(ctx, userId, key, now, resetBefore, limit)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(row.Value)
}

func resetAttempts(ctx context.Context, metadata port.UserMetadataRepository, userId uint64, key string, now time.Time) error {
	_, err := metadata.Upsert(ctx, domain.UserMetadata{UserId: userId, Key: key, Value: "0", CreatedAt: now, UpdatedAt: &now})
	return err
}

func (s *AuthDomainService) checkAccess(user domain.User) error {
	if user.IsDeleted {
		return fmt.Errorf("%w: account was deleted", domain.ErrForbidden)
	}
	if user.LockedUntil != nil && user.LockedUntil.After(s.now()) {
		return domain.ErrUserLocked
	}
	if user.EmailVerifiedAt == nil {
		return domain.ErrEmailNotVerified
	}
	return nil
}

func validatePassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < minPasswordLength {
		return fmt.Errorf("%w: password must be at least %d characters", domain.ErrInvalidInput, minPasswordLength)
	}
	if length > maxPasswordLength {
		return fmt.Errorf("%w: password must be at most %d characters", domain.ErrInvalidInput, maxPasswordLength)
	}
	if len(password) > maxPasswordBytes {
		return fmt.Errorf("%w: password must be at most %d bytes", domain.ErrInvalidInput, maxPasswordBytes)
	}
	return nil
}

func validateImage(image string) error {
	if utf8.RuneCountInString(image) > maxImageLength {
		return fmt.Errorf("%w: image must be at most %d characters", domain.ErrInvalidInput, maxImageLength)
	}
	address, err := url.Parse(image)
	if err != nil || address.Scheme != "https" || address.Host == "" {
		return fmt.Errorf("%w: image must be an https URL", domain.ErrInvalidInput)
	}
	return nil
}

func generatedImage(name string) string {
	return "https://api.dicebear.com/9.x/initials/svg?seed=" + url.QueryEscape(name)
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if utf8.RuneCountInString(email) > maxEmailLength {
		return "", fmt.Errorf("%w: email must be at most %d characters", domain.ErrInvalidInput, maxEmailLength)
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", fmt.Errorf("%w: email is invalid", domain.ErrInvalidInput)
	}
	return email, nil
}
