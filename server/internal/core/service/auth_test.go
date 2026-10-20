package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

var now = time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)

type fakeUsers struct {
	users  map[uint64]domain.User
	nextId uint64
}

func (f *fakeUsers) FindById(_ context.Context, id uint64) (domain.User, error) {
	user, ok := f.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (domain.User, error) {
	for _, user := range f.users {
		if !user.IsDeleted && strings.EqualFold(user.Email, email) {
			return user, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

func (f *fakeUsers) Create(ctx context.Context, user domain.User) (domain.User, error) {
	if _, err := f.FindByEmail(ctx, user.Email); err == nil {
		return domain.User{}, domain.ErrEmailTaken
	}
	f.nextId++
	user.Id = f.nextId
	f.users[user.Id] = user
	return user, nil
}

func (f *fakeUsers) Update(_ context.Context, user domain.User) (domain.User, error) {
	if _, ok := f.users[user.Id]; !ok {
		return domain.User{}, domain.ErrNotFound
	}
	f.users[user.Id] = user
	return user, nil
}

func (f *fakeUsers) UpdatePassword(_ context.Context, user domain.User) (domain.User, error) {
	stored, ok := f.users[user.Id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	stored.Password = user.Password
	stored.PasswordChangedAt = user.PasswordChangedAt
	stored.EmailVerifiedAt = user.EmailVerifiedAt
	stored.UpdatedAt = user.UpdatedAt
	stored.Version++
	f.users[user.Id] = stored
	return stored, nil
}

type fakeIdentities struct {
	identities []domain.UserIdentity
}

func (f *fakeIdentities) FindByProviderSubject(_ context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error) {
	for _, identity := range f.identities {
		if identity.Provider == provider && identity.ProviderSubject == subject {
			return identity, nil
		}
	}
	return domain.UserIdentity{}, domain.ErrNotFound
}

func (f *fakeIdentities) Create(_ context.Context, identity domain.UserIdentity) (domain.UserIdentity, error) {
	identity.Id = uint64(len(f.identities) + 1)
	f.identities = append(f.identities, identity)
	return identity, nil
}

type metadataKey struct {
	userId uint64
	key    string
}

type fakeMetadata struct {
	rows map[metadataKey]domain.UserMetadata
}

func (f *fakeMetadata) FindByKey(_ context.Context, userId uint64, key string) (domain.UserMetadata, error) {
	metadata, ok := f.rows[metadataKey{userId, key}]
	if !ok {
		return domain.UserMetadata{}, domain.ErrNotFound
	}
	return metadata, nil
}

func (f *fakeMetadata) Upsert(_ context.Context, metadata domain.UserMetadata) (domain.UserMetadata, error) {
	f.rows[metadataKey{metadata.UserId, metadata.Key}] = metadata
	return metadata, nil
}

type fakeHasher struct {
	compares int
}

func (f *fakeHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (f *fakeHasher) Compare(hash string, password string) error {
	f.compares++
	if hash != "hashed:"+password {
		return domain.ErrInvalidCredentials
	}
	return nil
}

type authFixture struct {
	svc        *AuthDomainService
	users      *fakeUsers
	identities *fakeIdentities
	metadata   *fakeMetadata
	hasher     *fakeHasher
}

func newAuthFixture(users ...domain.User) authFixture {
	f := authFixture{
		users:      &fakeUsers{users: map[uint64]domain.User{}},
		identities: &fakeIdentities{},
		metadata:   &fakeMetadata{rows: map[metadataKey]domain.UserMetadata{}},
		hasher:     &fakeHasher{},
	}
	for _, user := range users {
		f.users.users[user.Id] = user
		f.users.nextId = max(f.users.nextId, user.Id)
	}
	f.svc = NewAuthDomainService(f.users, f.identities, f.metadata, f.hasher)
	f.svc.now = func() time.Time { return now }
	return f
}

func passwordUser(id uint64, email string, password string) domain.User {
	return domain.User{Id: id, Name: "Alice", Email: email, Password: new("hashed:" + password), EmailVerifiedAt: new(now), Version: 1, CreatedAt: now}
}

func TestRegister(t *testing.T) {
	f := newAuthFixture()
	user, err := f.svc.Register(context.Background(), domain.SignUpCommand{
		Name:     "  Alice ",
		Email:    " Alice@Example.COM ",
		Password: "correct-horse",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if user.Id == 0 || user.Name != "Alice" || user.Email != "alice@example.com" {
		t.Fatalf("user = %+v, want trimmed name and lowercased email", user)
	}
	if user.Password == nil || *user.Password != "hashed:correct-horse" {
		t.Fatalf("password = %v, want the hash", user.Password)
	}
	if user.PasswordChangedAt == nil || !user.PasswordChangedAt.Equal(now) {
		t.Fatalf("password changed at = %v, want %v", user.PasswordChangedAt, now)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatalf("email verified at = %v, want nil", user.EmailVerifiedAt)
	}
}

func TestRegister_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		command domain.SignUpCommand
	}{
		{"missing name", domain.SignUpCommand{Name: " ", Email: "a@example.com", Password: "password1"}},
		{"invalid email", domain.SignUpCommand{Name: "A", Email: "not-an-email", Password: "password1"}},
		{"email with display name", domain.SignUpCommand{Name: "A", Email: "A <a@example.com>", Password: "password1"}},
		{"short password", domain.SignUpCommand{Name: "A", Email: "a@example.com", Password: "short"}},
		{"long password", domain.SignUpCommand{Name: "A", Email: "a@example.com", Password: strings.Repeat("x", 73)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture()
			_, err := f.svc.Register(context.Background(), tt.command)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if len(f.users.users) != 0 {
				t.Fatalf("created %d users, want 0", len(f.users.users))
			}
		})
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
	_, err := f.svc.Register(context.Background(), domain.SignUpCommand{
		Name:     "Alice",
		Email:    "ALICE@example.com",
		Password: "password2",
	})
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("err = %v, want %v", err, domain.ErrEmailTaken)
	}
}

func TestAuthenticate(t *testing.T) {
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
	user, err := f.svc.Authenticate(context.Background(), " Alice@Example.com", "password1")
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if user.Id != 1 {
		t.Fatalf("user id = %d, want 1", user.Id)
	}
}

func TestAuthenticate_Error(t *testing.T) {
	locked := passwordUser(1, "alice@example.com", "password1")
	locked.LockedUntil = new(now.Add(time.Hour))
	expiredLock := passwordUser(1, "alice@example.com", "password1")
	expiredLock.LockedUntil = new(now.Add(-time.Hour))
	googleOnly := domain.User{Id: 1, Name: "Alice", Email: "alice@example.com", CreatedAt: now}
	deleted := passwordUser(1, "alice@example.com", "password1")
	deleted.IsDeleted = true
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil

	tests := []struct {
		name     string
		user     domain.User
		email    string
		password string
		want     error
	}{
		{"unverified with right password", unverified, "alice@example.com", "password1", domain.ErrEmailNotVerified},
		{"unverified with wrong password", unverified, "alice@example.com", "nope", domain.ErrInvalidCredentials},
		{"wrong password", passwordUser(1, "alice@example.com", "password1"), "alice@example.com", "nope", domain.ErrInvalidCredentials},
		{"unknown email", passwordUser(1, "alice@example.com", "password1"), "bob@example.com", "password1", domain.ErrInvalidCredentials},
		{"google only account", googleOnly, "alice@example.com", "password1", domain.ErrInvalidCredentials},
		{"deleted account", deleted, "alice@example.com", "password1", domain.ErrInvalidCredentials},
		{"locked with right password", locked, "alice@example.com", "password1", domain.ErrUserLocked},
		{"locked with wrong password", locked, "alice@example.com", "nope", domain.ErrInvalidCredentials},
		{"expired lock", expiredLock, "alice@example.com", "password1", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(tt.user)
			_, err := f.svc.Authenticate(context.Background(), tt.email, tt.password)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if f.hasher.compares != 1 {
				t.Fatalf("hash compares = %d, want 1 so timing does not reveal the account", f.hasher.compares)
			}
		})
	}
}

func TestAuthenticate_UnverifiedReturnsUser(t *testing.T) {
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(unverified)

	user, err := f.svc.Authenticate(context.Background(), "alice@example.com", "password1")
	if !errors.Is(err, domain.ErrEmailNotVerified) || user.Id != 1 {
		t.Fatalf("Authenticate = user %d, %v, want user 1 and %v", user.Id, err, domain.ErrEmailNotVerified)
	}
}

func TestVerificationEmailDue(t *testing.T) {
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil

	tests := []struct {
		name      string
		user      domain.User
		expiresAt *time.Time
		want      bool
	}{
		{"never sent", unverified, nil, true},
		{"last link still valid", unverified, new(now.Add(time.Minute)), false},
		{"last link expires now", unverified, new(now), true},
		{"last link expired", unverified, new(now.Add(-time.Minute)), true},
		{"already verified", passwordUser(1, "alice@example.com", "password1"), nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(tt.user)
			if tt.expiresAt != nil {
				if err := f.svc.RecordVerificationEmail(context.Background(), tt.user.Id, *tt.expiresAt); err != nil {
					t.Fatalf("RecordVerificationEmail: %v", err)
				}
			}
			due, err := f.svc.VerificationEmailDue(context.Background(), tt.user)
			if err != nil || due != tt.want {
				t.Fatalf("VerificationEmailDue = %v, %v, want %v", due, err, tt.want)
			}
		})
	}
}

func TestRecordVerificationEmail(t *testing.T) {
	f := newAuthFixture()
	expiresAt := time.Date(2026, 10, 21, 17, 30, 0, 0, time.FixedZone("IST", 5*60*60+30*60))
	if err := f.svc.RecordVerificationEmail(context.Background(), 1, expiresAt); err != nil {
		t.Fatalf("RecordVerificationEmail: %v", err)
	}
	stored := f.metadata.rows[metadataKey{1, domain.EmailVerificationExpiresAt}]
	if stored.Value != "2026-10-21T12:00:00Z" {
		t.Fatalf("value = %q, want the expiry in UTC RFC 3339", stored.Value)
	}
}

func TestVerifyEmail(t *testing.T) {
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(unverified)

	user, err := f.svc.VerifyEmail(context.Background(), "alice@example.com")
	if err != nil {
		t.Fatalf("VerifyEmail: %v", err)
	}
	stored := f.users.users[1]
	if user.EmailVerifiedAt == nil || stored.EmailVerifiedAt == nil || !stored.EmailVerifiedAt.Equal(now) {
		t.Fatalf("email verified at = %v, want %v", stored.EmailVerifiedAt, now)
	}

	f.svc.now = func() time.Time { return now.Add(time.Hour) }
	again, err := f.svc.VerifyEmail(context.Background(), "alice@example.com")
	if err != nil || !again.EmailVerifiedAt.Equal(now) {
		t.Fatalf("second VerifyEmail = %v, %v, want the first timestamp kept", again.EmailVerifiedAt, err)
	}
}

func TestVerifyEmail_UnknownEmail(t *testing.T) {
	f := newAuthFixture()
	if _, err := f.svc.VerifyEmail(context.Background(), "bob@example.com"); !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("err = %v, want %v", err, domain.ErrInvalidToken)
	}
}

func googleIdentity() domain.ExternalIdentity {
	return domain.ExternalIdentity{
		Provider:      domain.GOOGLE,
		Subject:       "google-123",
		Email:         "Alice@Example.com",
		EmailVerified: true,
		Name:          "Alice G",
		Picture:       "https://example.com/alice.png",
	}
}

func TestResolveExternalIdentity_NewUser(t *testing.T) {
	f := newAuthFixture()
	user, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if user.Id == 0 || user.Email != "alice@example.com" || user.Name != "Alice G" || user.Image != "https://example.com/alice.png" {
		t.Fatalf("user = %+v", user)
	}
	if user.Password != nil {
		t.Fatalf("password = %v, want nil", *user.Password)
	}
	if user.EmailVerifiedAt == nil {
		t.Fatal("email verified at is nil, want set")
	}
	if len(f.identities.identities) != 1 || f.identities.identities[0].UserId != user.Id || f.identities.identities[0].ProviderSubject != "google-123" {
		t.Fatalf("identities = %+v", f.identities.identities)
	}
}

func TestResolveExternalIdentity_NameFallsBackToEmail(t *testing.T) {
	f := newAuthFixture()
	identity := googleIdentity()
	identity.Name = ""
	user, err := f.svc.ResolveExternalIdentity(context.Background(), identity)
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if user.Name != "alice" {
		t.Fatalf("name = %q, want %q", user.Name, "alice")
	}
}

func TestResolveExternalIdentity_ExistingIdentity(t *testing.T) {
	f := newAuthFixture(domain.User{Id: 7, Name: "Alice", Email: "old@example.com", EmailVerifiedAt: new(now), CreatedAt: now})
	f.identities.identities = []domain.UserIdentity{{Id: 1, UserId: 7, Provider: domain.GOOGLE, ProviderSubject: "google-123"}}

	user, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if user.Id != 7 {
		t.Fatalf("user id = %d, want 7", user.Id)
	}
	if len(f.users.users) != 1 || len(f.identities.identities) != 1 {
		t.Fatalf("users = %d, identities = %d, want 1 and 1", len(f.users.users), len(f.identities.identities))
	}
}

func TestResolveExternalIdentity_LinksVerifiedAccount(t *testing.T) {
	existing := passwordUser(3, "alice@example.com", "password1")
	existing.EmailVerifiedAt = new(now.Add(-time.Hour))
	f := newAuthFixture(existing)

	user, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if user.Id != 3 {
		t.Fatalf("user id = %d, want 3", user.Id)
	}
	if user.Password == nil {
		t.Fatal("password was cleared on a verified account")
	}
	if len(f.identities.identities) != 1 || f.identities.identities[0].UserId != 3 {
		t.Fatalf("identities = %+v, want one linked to user 3", f.identities.identities)
	}
}

func TestResolveExternalIdentity_LinksUnverifiedAccount(t *testing.T) {
	unverified := passwordUser(3, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(unverified)

	user, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	stored := f.users.users[3]
	if user.Password != nil || stored.Password != nil {
		t.Fatal("password kept on an unverified account, want it cleared")
	}
	if stored.EmailVerifiedAt == nil || !stored.EmailVerifiedAt.Equal(now) {
		t.Fatalf("email verified at = %v, want %v", stored.EmailVerifiedAt, now)
	}
	if len(f.identities.identities) != 1 || f.identities.identities[0].UserId != 3 {
		t.Fatalf("identities = %+v, want one linked to user 3", f.identities.identities)
	}
}

func TestResolveExternalIdentity_Error(t *testing.T) {
	locked := passwordUser(3, "alice@example.com", "password1")
	locked.EmailVerifiedAt = new(now)
	locked.LockedUntil = new(now.Add(time.Hour))
	unverified := googleIdentity()
	unverified.EmailVerified = false

	tests := []struct {
		name     string
		users    []domain.User
		identity domain.ExternalIdentity
		want     error
	}{
		{"unverified google email", nil, unverified, domain.ErrEmailNotVerified},
		{"locked account", []domain.User{locked}, googleIdentity(), domain.ErrUserLocked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(tt.users...)
			_, err := f.svc.ResolveExternalIdentity(context.Background(), tt.identity)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGetActiveUser(t *testing.T) {
	deleted := passwordUser(2, "deleted@example.com", "password1")
	deleted.IsDeleted = true
	locked := passwordUser(3, "locked@example.com", "password1")
	locked.LockedUntil = new(now.Add(time.Hour))
	unverified := passwordUser(4, "unverified@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"), deleted, locked, unverified)

	tests := []struct {
		name string
		id   uint64
		want error
	}{
		{"active", 1, nil},
		{"deleted", 2, domain.ErrInvalidToken},
		{"locked", 3, domain.ErrUserLocked},
		{"unverified", 4, domain.ErrEmailNotVerified},
		{"missing", 99, domain.ErrInvalidToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := f.svc.GetActiveUser(context.Background(), tt.id)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want == nil && user.Id != tt.id {
				t.Fatalf("user id = %d, want %d", user.Id, tt.id)
			}
		})
	}
}

func TestFindPasswordAccount(t *testing.T) {
	googleOnly := domain.User{Id: 2, Name: "Bob", Email: "bob@example.com", EmailVerifiedAt: new(now), Version: 1, CreatedAt: now}
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"), googleOnly)

	tests := []struct {
		name   string
		email  string
		wantId uint64
		want   error
	}{
		{"password account", " Alice@Example.com ", 1, nil},
		{"google only account", "bob@example.com", 0, domain.ErrNotFound},
		{"unknown email", "carol@example.com", 0, domain.ErrNotFound},
		{"invalid email", "not-an-email", 0, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := f.svc.FindPasswordAccount(context.Background(), tt.email)
			if !errors.Is(err, tt.want) || user.Id != tt.wantId {
				t.Fatalf("FindPasswordAccount = user %d, %v, want user %d and %v", user.Id, err, tt.wantId, tt.want)
			}
		})
	}
}

func TestFindTokenUser(t *testing.T) {
	deleted := passwordUser(2, "deleted@example.com", "password1")
	deleted.IsDeleted = true
	unverified := passwordUser(3, "unverified@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"), deleted, unverified)

	tests := []struct {
		name string
		id   uint64
		want error
	}{
		{"active", 1, nil},
		{"unverified", 3, nil},
		{"deleted", 2, domain.ErrInvalidToken},
		{"missing", 99, domain.ErrInvalidToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := f.svc.FindTokenUser(context.Background(), tt.id)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want == nil && user.Id != tt.id {
				t.Fatalf("user id = %d, want %d", user.Id, tt.id)
			}
		})
	}
}

func TestResetPassword(t *testing.T) {
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(unverified)

	user, err := f.svc.ResetPassword(context.Background(), unverified, "new-password")
	if err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	stored := f.users.users[1]
	if user.Version != 2 || stored.Version != 2 {
		t.Fatalf("version = %d, stored %d, want 2", user.Version, stored.Version)
	}
	if stored.Password == nil || *stored.Password != "hashed:new-password" {
		t.Fatalf("password = %v, want the new hash", stored.Password)
	}
	if stored.PasswordChangedAt == nil || !stored.PasswordChangedAt.Equal(now) {
		t.Fatalf("password changed at = %v, want %v", stored.PasswordChangedAt, now)
	}
	if stored.EmailVerifiedAt == nil || !stored.EmailVerifiedAt.Equal(now) {
		t.Fatalf("email verified at = %v, want %v", stored.EmailVerifiedAt, now)
	}
}

func TestResetPassword_KeepsVerifiedAt(t *testing.T) {
	verified := passwordUser(1, "alice@example.com", "password1")
	verified.EmailVerifiedAt = new(now.Add(-time.Hour))
	f := newAuthFixture(verified)

	user, err := f.svc.ResetPassword(context.Background(), verified, "new-password")
	if err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if !user.EmailVerifiedAt.Equal(now.Add(-time.Hour)) {
		t.Fatalf("email verified at = %v, want the original timestamp kept", user.EmailVerifiedAt)
	}
}

func TestResetPassword_InvalidPassword(t *testing.T) {
	for _, password := range []string{"short", strings.Repeat("x", 73)} {
		t.Run(password, func(t *testing.T) {
			alice := passwordUser(1, "alice@example.com", "password1")
			f := newAuthFixture(alice)
			if _, err := f.svc.ResetPassword(context.Background(), alice, password); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if stored := f.users.users[1]; stored.Version != 1 || *stored.Password != "hashed:password1" {
				t.Fatalf("stored = %+v, want the password and version unchanged", stored)
			}
		})
	}
}
