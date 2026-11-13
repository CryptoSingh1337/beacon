package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

var now = time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)

type fakeUsers struct {
	users             map[uint64]domain.User
	nextId            uint64
	createErr         error
	updatePasswordErr error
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

func (f *fakeUsers) LockById(ctx context.Context, id uint64) (domain.User, error) {
	user, err := f.FindById(ctx, id)
	if err != nil || user.IsDeleted {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (f *fakeUsers) Create(ctx context.Context, user domain.User) (domain.User, error) {
	if f.createErr != nil {
		return domain.User{}, f.createErr
	}
	if _, err := f.FindByEmail(ctx, user.Email); err == nil {
		return domain.User{}, domain.ErrEmailTaken
	}
	f.nextId++
	user.Id = f.nextId
	f.users[user.Id] = user
	return user, nil
}

func (f *fakeUsers) Update(_ context.Context, user domain.User) (domain.User, error) {
	stored, ok := f.users[user.Id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	user.Password, user.PasswordChangedAt, user.Version = stored.Password, stored.PasswordChangedAt, stored.Version
	f.users[user.Id] = user
	return user, nil
}

func (f *fakeUsers) UpdatePassword(_ context.Context, user domain.User) (domain.User, error) {
	if f.updatePasswordErr != nil {
		return domain.User{}, f.updatePasswordErr
	}
	stored, ok := f.users[user.Id]
	if !ok || stored.Version != user.Version {
		return domain.User{}, domain.ErrNotFound
	}
	stored.Password = user.Password
	stored.PasswordChangedAt = user.PasswordChangedAt
	stored.EmailVerifiedAt = user.EmailVerifiedAt
	stored.Version++
	f.users[user.Id] = stored
	return stored, nil
}

func (f *fakeUsers) UpdateProfile(_ context.Context, user domain.User) (domain.User, error) {
	stored, ok := f.users[user.Id]
	if !ok || stored.IsDeleted {
		return domain.User{}, domain.ErrNotFound
	}
	stored.Name = user.Name
	stored.Image = user.Image
	f.users[user.Id] = stored
	return stored, nil
}

func (f *fakeUsers) IncrementVersion(_ context.Context, id uint64) (domain.User, error) {
	stored, ok := f.users[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	stored.Version++
	f.users[id] = stored
	return stored, nil
}

func (f *fakeUsers) Delete(_ context.Context, id uint64) (domain.User, error) {
	stored, ok := f.users[id]
	if !ok || stored.IsDeleted {
		return domain.User{}, domain.ErrNotFound
	}
	stored.IsDeleted = true
	stored.Version++
	f.users[id] = stored
	return stored, nil
}

type fakeIdentities struct {
	identities []domain.UserIdentity
	createErr  error
}

func (f *fakeIdentities) FindByProviderSubject(_ context.Context, provider domain.AuthProvider, subject string) (domain.UserIdentity, error) {
	for _, identity := range f.identities {
		if !identity.IsDeleted && identity.Provider == provider && identity.ProviderSubject == subject {
			return identity, nil
		}
	}
	return domain.UserIdentity{}, domain.ErrNotFound
}

func (f *fakeIdentities) Create(_ context.Context, identity domain.UserIdentity) (domain.UserIdentity, error) {
	if f.createErr != nil {
		return domain.UserIdentity{}, f.createErr
	}
	identity.Id = uint64(len(f.identities) + 1)
	f.identities = append(f.identities, identity)
	return identity, nil
}

func (f *fakeIdentities) DeleteByUser(_ context.Context, userId uint64) error {
	for i := range f.identities {
		if f.identities[i].UserId == userId {
			f.identities[i].IsDeleted = true
		}
	}
	return nil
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

func (f *fakeMetadata) UpsertIfUpdatedBefore(_ context.Context, metadata domain.UserMetadata, before time.Time) (domain.UserMetadata, error) {
	if row, ok := f.rows[metadataKey{metadata.UserId, metadata.Key}]; ok && !row.UpdatedAt.Before(before) {
		return domain.UserMetadata{}, domain.ErrNotFound
	}
	f.rows[metadataKey{metadata.UserId, metadata.Key}] = metadata
	return metadata, nil
}

func (f *fakeMetadata) Increment(_ context.Context, userId uint64, key string, at time.Time, resetBefore time.Time, limit int) (domain.UserMetadata, error) {
	count := 1
	if row, ok := f.rows[metadataKey{userId, key}]; ok && !row.UpdatedAt.Before(resetBefore) {
		previous, _ := strconv.Atoi(row.Value)
		if previous >= limit {
			return domain.UserMetadata{}, domain.ErrNotFound
		}
		count = previous + 1
	}
	row := domain.UserMetadata{UserId: userId, Key: key, Value: strconv.Itoa(count), CreatedAt: at, UpdatedAt: &at}
	f.rows[metadataKey{userId, key}] = row
	return row, nil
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
	svc           *AuthDomainService
	users         *fakeUsers
	identities    *fakeIdentities
	metadata      *fakeMetadata
	organizations *fakeOrganizations
	hasher        *fakeHasher
}

func newAuthFixture(users ...domain.User) authFixture {
	f := authFixture{
		users:         &fakeUsers{users: map[uint64]domain.User{}},
		identities:    &fakeIdentities{},
		metadata:      &fakeMetadata{rows: map[metadataKey]domain.UserMetadata{}},
		organizations: newFakeOrganizations(),
		hasher:        &fakeHasher{},
	}
	for _, user := range users {
		f.users.users[user.Id] = user
		f.users.nextId = max(f.users.nextId, user.Id)
	}
	f.svc = NewAuthDomainService(f.users, f.identities, f.metadata, f.organizations, f.hasher)
	f.svc.now = func() time.Time { return now }
	return f
}

func (f authFixture) checkPersonalOrganization(t *testing.T, user domain.User) {
	t.Helper()
	organization, err := f.organizations.FindById(context.Background(), 1)
	if err != nil || len(f.organizations.organizations) != 1 || organization.Name != user.Name || organization.CreatedBy != user.Id {
		t.Fatalf("organizations = %+v, want one named %q created by user %d", f.organizations.organizations, user.Name, user.Id)
	}
	owner, err := f.organizations.FindMember(context.Background(), organization.Id, user.Id)
	if err != nil || owner.Role != domain.OWNER {
		t.Fatalf("member = %+v, %v, want user %d as OWNER", owner, err, user.Id)
	}
}

func passwordUser(id uint64, email string, password string) domain.User {
	return domain.User{Id: id, Name: "Alice", Email: email, Password: new("hashed:" + password), EmailVerifiedAt: new(now), Version: 1, CreatedAt: now}
}

func TestRegister(t *testing.T) {
	f := newAuthFixture()
	user, err := f.svc.NewUser(domain.SignUpCommand{
		Name:     "  Alice ",
		Email:    " Alice@Example.COM ",
		Password: "correct-horse",
	})
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	user, organization, err := f.svc.Register(context.Background(), user)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if organization.Id != 1 || organization.Name != "Alice" {
		t.Fatalf("organization = %+v, want the personal organization", organization)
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
	f.checkPersonalOrganization(t, user)
}

func TestNewUser_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		command domain.SignUpCommand
	}{
		{"missing name", domain.SignUpCommand{Name: " ", Email: "a@example.com", Password: "password1"}},
		{"name over 255 characters", domain.SignUpCommand{Name: strings.Repeat("é", 256), Email: "a@example.com", Password: "password1"}},
		{"invalid email", domain.SignUpCommand{Name: "A", Email: "not-an-email", Password: "password1"}},
		{"email over 255 characters", domain.SignUpCommand{Name: "A", Email: strings.Repeat("a", 244) + "@example.com", Password: "password1"}},
		{"email with display name", domain.SignUpCommand{Name: "A", Email: "A <a@example.com>", Password: "password1"}},
		{"short password", domain.SignUpCommand{Name: "A", Email: "a@example.com", Password: "short"}},
		{"short multibyte password", domain.SignUpCommand{Name: "A", Email: "a@example.com", Password: strings.Repeat("é", 7)}},
		{"long password", domain.SignUpCommand{Name: "A", Email: "a@example.com", Password: strings.Repeat("x", 21)}},
		{"password over 72 bytes", domain.SignUpCommand{Name: "A", Email: "a@example.com", Password: strings.Repeat("🚀", 19)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newAuthFixture().svc.NewUser(tt.command)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
}

func TestNewUser_LengthLimits(t *testing.T) {
	name := strings.Repeat("é", 255)
	email := strings.Repeat("a", 243) + "@example.com"
	user, err := newAuthFixture().svc.NewUser(domain.SignUpCommand{Name: name, Email: email, Password: "password1"})
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	if user.Name != name || user.Email != email {
		t.Fatalf("user = %+v, want the 255-character name and email", user)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
	user, err := f.svc.NewUser(domain.SignUpCommand{
		Name:     "Alice",
		Email:    "ALICE@example.com",
		Password: "password2",
	})
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	_, _, err = f.svc.Register(context.Background(), user)
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("err = %v, want %v", err, domain.ErrEmailTaken)
	}
}

func TestAuthenticate(t *testing.T) {
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
	user, err := f.svc.Authenticate(context.Background(), " Alice@Example.com", "password1", testIp)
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
			_, err := f.svc.Authenticate(context.Background(), tt.email, tt.password, testIp)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if f.hasher.compares != 1 {
				t.Fatalf("hash compares = %d, want 1 so timing does not reveal the account", f.hasher.compares)
			}
		})
	}
}

func TestConfirmPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     error
		message  string
	}{
		{"right password", "password1", nil, ""},
		{"wrong password", "nope", domain.ErrInvalidInput, "invalid input: current password is incorrect"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
			user, err := f.svc.ConfirmPassword(context.Background(), "alice@example.com", tt.password, testIp)
			if !errors.Is(err, tt.want) || (err != nil && err.Error() != tt.message) {
				t.Fatalf("err = %v, want %v with message %q", err, tt.want, tt.message)
			}
			if tt.want == nil && user.Id != 1 {
				t.Fatalf("user = %+v, want user 1", user)
			}
		})
	}
}

const testIp = "192.0.2.1"

type signInAttempt struct {
	at       time.Duration
	ip       string
	password string
}

func wrongPasswords(at time.Duration, ip string, count int) []signInAttempt {
	return slices.Repeat([]signInAttempt{{at, ip, "nope"}}, count)
}

func wrongPasswordsUpToAccountLimit() []signInAttempt {
	var attempts []signInAttempt
	for i := range maxAccountSignInAttempts / maxIpSignInAttempts {
		attempts = append(attempts, wrongPasswords(0, fmt.Sprintf("203.0.113.%d", i+1), maxIpSignInAttempts)...)
	}
	return attempts
}

func TestAuthenticate_FailedAttempts(t *testing.T) {
	ipLimit := wrongPasswords(0, testIp, maxIpSignInAttempts)
	accountLimit := wrongPasswordsUpToAccountLimit()
	afterLock := signInLockDuration + time.Second
	tests := []struct {
		name           string
		attempts       []signInAttempt
		wait           time.Duration
		changePassword bool
		password       string
		want           error
	}{
		{"wrong password up to the IP limit", ipLimit[1:], 0, false, "nope", domain.ErrInvalidCredentials},
		{"right password past the IP limit", ipLimit, 0, false, "password1", domain.ErrTooManyAttempts},
		{"before the IP lock expires", ipLimit, signInLockDuration, false, "password1", domain.ErrTooManyAttempts},
		{"after the IP lock expires", ipLimit, afterLock, false, "password1", nil},
		{"blocked attempts don't extend the IP lock", slices.Concat(ipLimit, wrongPasswords(10*time.Minute, testIp, 3)), afterLock, false, "password1", nil},
		{"another IP past its limit", wrongPasswords(0, "198.51.100.1", 50), 0, false, "password1", nil},
		{"right password past the account limit", accountLimit, 0, false, "password1", domain.ErrTooManyAttempts},
		{"before the account lock expires", accountLimit, signInLockDuration, false, "password1", domain.ErrTooManyAttempts},
		{"blocked attempts don't extend the account lock", slices.Concat(accountLimit, wrongPasswords(10*time.Minute, testIp, 3)), afterLock, false, "password1", nil},
		{"success clears earlier failures", slices.Concat(ipLimit[1:], []signInAttempt{{0, testIp, "password1"}}, ipLimit[1:]), 0, false, "nope", domain.ErrInvalidCredentials},
		{"a password change lifts the IP lock", ipLimit, time.Second, true, "password1", nil},
		{"a password change lifts the account lock", accountLimit, time.Second, true, "password1", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
			for _, attempt := range tt.attempts {
				f.svc.now = func() time.Time { return now.Add(attempt.at) }
				_, _ = f.svc.Authenticate(context.Background(), "alice@example.com", attempt.password, attempt.ip)
			}
			f.svc.now = func() time.Time { return now.Add(tt.wait) }
			if tt.changePassword {
				if _, err := f.svc.SetPassword(context.Background(), f.users.users[1], "password1"); err != nil {
					t.Fatalf("SetPassword: %v", err)
				}
			}
			compares := f.hasher.compares

			_, err := f.svc.Authenticate(context.Background(), "alice@example.com", tt.password, testIp)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			wantCompares := 1
			if errors.Is(tt.want, domain.ErrTooManyAttempts) {
				wantCompares = 0
			}
			if f.hasher.compares-compares != wantCompares {
				t.Fatalf("hash compares = %d, want %d", f.hasher.compares-compares, wantCompares)
			}
		})
	}
}

func TestAuthenticate_CountsIpv6ByPrefix(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want error
	}{
		{"same /64", "2001:db8:1:2::8", domain.ErrTooManyAttempts},
		{"another /64", "2001:db8:1:3::7", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
			for _, attempt := range wrongPasswords(0, "2001:db8:1:2::7", maxIpSignInAttempts) {
				_, _ = f.svc.Authenticate(context.Background(), "alice@example.com", attempt.password, attempt.ip)
			}
			if _, err := f.svc.Authenticate(context.Background(), "alice@example.com", "password1", tt.ip); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAuthenticate_BlockedAttemptsAreNotCounted(t *testing.T) {
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
	for _, attempt := range wrongPasswordsUpToAccountLimit() {
		_, _ = f.svc.Authenticate(context.Background(), "alice@example.com", attempt.password, attempt.ip)
	}
	_, _ = f.svc.Authenticate(context.Background(), "alice@example.com", "nope", "203.0.113.1")
	if _, err := f.svc.Authenticate(context.Background(), "alice@example.com", "nope", testIp); !errors.Is(err, domain.ErrTooManyAttempts) {
		t.Fatalf("err = %v, want %v", err, domain.ErrTooManyAttempts)
	}

	counts := map[string]string{
		domain.FailedSignInAttempts: strconv.Itoa(maxAccountSignInAttempts),
		signInIpKey("203.0.113.1"):  strconv.Itoa(maxIpSignInAttempts),
		signInIpKey(testIp):         "",
	}
	for key, want := range counts {
		if got := f.metadata.rows[metadataKey{1, key}].Value; got != want {
			t.Fatalf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestAuthenticate_UnverifiedReturnsUser(t *testing.T) {
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(unverified)

	user, err := f.svc.Authenticate(context.Background(), "alice@example.com", "password1", testIp)
	if !errors.Is(err, domain.ErrEmailNotVerified) || user.Id != 1 {
		t.Fatalf("Authenticate = user %d, %v, want user 1 and %v", user.Id, err, domain.ErrEmailNotVerified)
	}
}

func TestClaimVerificationEmail(t *testing.T) {
	unverified := passwordUser(1, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil
	f := newAuthFixture(unverified)
	lifetime := 30 * time.Minute

	claims := []struct {
		wait time.Duration
		want bool
	}{
		{0, true},
		{lifetime, false},
		{lifetime + time.Second, true},
	}
	for _, tt := range claims {
		f.svc.now = func() time.Time { return now.Add(tt.wait) }
		due, err := f.svc.ClaimVerificationEmail(context.Background(), unverified, lifetime)
		if err != nil || due != tt.want {
			t.Fatalf("ClaimVerificationEmail after %v = %v, %v, want %v", tt.wait, due, err, tt.want)
		}
	}
	lastClaim := now.Add(lifetime + time.Second)
	stored := f.metadata.rows[metadataKey{1, domain.EmailVerificationExpiresAt}]
	if want := lastClaim.Add(lifetime).UTC().Format(time.RFC3339); stored.Value != want {
		t.Fatalf("value = %q, want the last link's expiry %q", stored.Value, want)
	}

	verified := passwordUser(2, "bob@example.com", "password1")
	if due, err := f.svc.ClaimVerificationEmail(context.Background(), verified, lifetime); err != nil || due {
		t.Fatalf("ClaimVerificationEmail for a verified user = %v, %v, want false", due, err)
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
	user, organization, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if organization == nil || organization.Id != 1 {
		t.Fatalf("organization = %+v, want the personal organization", organization)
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
	f.checkPersonalOrganization(t, user)
}

func TestResolveExternalIdentity_NameFallsBackToEmail(t *testing.T) {
	f := newAuthFixture()
	identity := googleIdentity()
	identity.Name = ""
	user, _, err := f.svc.ResolveExternalIdentity(context.Background(), identity)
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

	user, organization, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if organization != nil {
		t.Fatalf("organization = %+v, want nil for an existing user", organization)
	}
	if user.Id != 7 {
		t.Fatalf("user id = %d, want 7", user.Id)
	}
	if len(f.users.users) != 1 || len(f.identities.identities) != 1 || len(f.organizations.organizations) != 0 {
		t.Fatalf("users = %d, identities = %d, organizations = %d, want 1, 1 and 0", len(f.users.users), len(f.identities.identities), len(f.organizations.organizations))
	}
}

func TestResolveExternalIdentity_LinksVerifiedAccount(t *testing.T) {
	existing := passwordUser(3, "alice@example.com", "password1")
	existing.EmailVerifiedAt = new(now.Add(-time.Hour))
	f := newAuthFixture(existing)

	user, organization, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if organization != nil {
		t.Fatalf("organization = %+v, want nil for an existing user", organization)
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

	user, organization, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if organization != nil {
		t.Fatalf("organization = %+v, want nil for an existing user", organization)
	}
	stored := f.users.users[3]
	if user.Password != nil || stored.Password != nil {
		t.Fatal("password kept on an unverified account, want it cleared")
	}
	if stored.Version != 2 {
		t.Fatalf("version = %d, want 2 so tokens issued for the old password stop working", stored.Version)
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
	deleted := passwordUser(7, "alice@example.com", "password1")
	deleted.IsDeleted = true
	linked := []domain.UserIdentity{{Id: 1, UserId: 7, Provider: domain.GOOGLE, ProviderSubject: "google-123"}}

	tests := []struct {
		name       string
		users      []domain.User
		identities []domain.UserIdentity
		identity   domain.ExternalIdentity
		want       error
	}{
		{"unverified google email", nil, nil, unverified, domain.ErrEmailNotVerified},
		{"locked account", []domain.User{locked}, nil, googleIdentity(), domain.ErrUserLocked},
		{"deleted account with a live identity", []domain.User{deleted}, linked, googleIdentity(), domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(tt.users...)
			f.identities.identities = tt.identities
			_, _, err := f.svc.ResolveExternalIdentity(context.Background(), tt.identity)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestResolveExternalIdentity_LostRace(t *testing.T) {
	verified := passwordUser(3, "alice@example.com", "password1")
	unverified := passwordUser(3, "alice@example.com", "password1")
	unverified.EmailVerifiedAt = nil

	tests := []struct {
		name  string
		users []domain.User
		race  func(f authFixture)
	}{
		{"new email registered meanwhile", nil, func(f authFixture) { f.users.createErr = domain.ErrEmailTaken }},
		{"unverified account changed meanwhile", []domain.User{unverified}, func(f authFixture) { f.users.updatePasswordErr = domain.ErrNotFound }},
		{"identity linked meanwhile", []domain.User{verified}, func(f authFixture) { f.identities.createErr = domain.ErrIdentityLinked }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(tt.users...)
			tt.race(f)
			_, _, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
			if !errors.Is(err, domain.ErrAccountChanged) {
				t.Fatalf("err = %v, want %v so the sign-in is retried", err, domain.ErrAccountChanged)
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
		name       string
		id         uint64
		wantFind   error
		wantActive error
	}{
		{"active", 1, nil, nil},
		{"deleted", 2, domain.ErrInvalidToken, domain.ErrInvalidToken},
		{"locked", 3, nil, domain.ErrUserLocked},
		{"unverified", 4, nil, domain.ErrEmailNotVerified},
		{"missing", 99, domain.ErrInvalidToken, domain.ErrInvalidToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := f.svc.FindTokenUser(context.Background(), tt.id)
			if !errors.Is(err, tt.wantFind) || (tt.wantFind == nil && user.Id != tt.id) {
				t.Fatalf("FindTokenUser = user %d, %v, want user %d and %v", user.Id, err, tt.id, tt.wantFind)
			}
			user, err = f.svc.GetActiveUser(context.Background(), tt.id)
			if !errors.Is(err, tt.wantActive) || (tt.wantActive == nil && user.Id != tt.id) {
				t.Fatalf("GetActiveUser = user %d, %v, want user %d and %v", user.Id, err, tt.id, tt.wantActive)
			}
		})
	}
}

func TestFindAccount(t *testing.T) {
	googleOnly := domain.User{Id: 2, Name: "Bob", Email: "bob@example.com", EmailVerifiedAt: new(now), Version: 1, CreatedAt: now}
	f := newAuthFixture(googleOnly)

	user, err := f.svc.FindAccount(context.Background(), " Bob@Example.com ")
	if err != nil || user.Id != 2 {
		t.Fatalf("FindAccount = user %d, %v, want user 2", user.Id, err)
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

func TestResetPassword(t *testing.T) {
	tests := []struct {
		name           string
		verifiedAt     *time.Time
		wantVerifiedAt time.Time
	}{
		{"verifies an unverified email", nil, now},
		{"keeps an earlier verification", new(now.Add(-time.Hour)), now.Add(-time.Hour)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alice := passwordUser(1, "alice@example.com", "password1")
			alice.EmailVerifiedAt = tt.verifiedAt
			f := newAuthFixture(alice)

			if _, err := f.svc.ResetPassword(context.Background(), alice, "new-password"); err != nil {
				t.Fatalf("ResetPassword: %v", err)
			}
			if stored := f.users.users[1]; stored.EmailVerifiedAt == nil || !stored.EmailVerifiedAt.Equal(tt.wantVerifiedAt) {
				t.Fatalf("email verified at = %v, want %v", stored.EmailVerifiedAt, tt.wantVerifiedAt)
			}
		})
	}
}

func TestClaimPasswordResetEmail(t *testing.T) {
	f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))

	claims := []struct {
		wait time.Duration
		want bool
	}{
		{0, true},
		{passwordResetEmailInterval, false},
		{passwordResetEmailInterval + time.Second, true},
	}
	for _, tt := range claims {
		f.svc.now = func() time.Time { return now.Add(tt.wait) }
		due, err := f.svc.ClaimPasswordResetEmail(context.Background(), 1)
		if err != nil || due != tt.want {
			t.Fatalf("ClaimPasswordResetEmail after %v = %v, %v, want %v", tt.wait, due, err, tt.want)
		}
	}
}

func TestResetPasswordAddsFirstPassword(t *testing.T) {
	googleOnly := domain.User{Id: 2, Name: "Bob", Email: "bob@example.com", EmailVerifiedAt: new(now), Version: 1, CreatedAt: now}
	f := newAuthFixture(googleOnly)

	if _, err := f.svc.ResetPassword(context.Background(), googleOnly, "new-password"); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	user, err := f.svc.Authenticate(context.Background(), "bob@example.com", "new-password", testIp)
	if err != nil || user.Id != 2 {
		t.Fatalf("Authenticate = user %d, %v, want user 2", user.Id, err)
	}
}

func TestSetPassword(t *testing.T) {
	tests := []struct {
		name        string
		version     uint64
		password    string
		want        error
		wantVersion uint64
		wantHash    string
	}{
		{"new password", 1, "new-password", nil, 2, "hashed:new-password"},
		{"20 multibyte characters", 1, strings.Repeat("é", 20), nil, 2, "hashed:" + strings.Repeat("é", 20)},
		{"72 bytes", 1, strings.Repeat("🚀", 18), nil, 2, "hashed:" + strings.Repeat("🚀", 18)},
		{"over 72 bytes", 1, strings.Repeat("🚀", 19), domain.ErrInvalidInput, 1, "hashed:password1"},
		{"stale version", 0, "new-password", domain.ErrInvalidToken, 1, "hashed:password1"},
		{"too short", 1, "short", domain.ErrInvalidInput, 1, "hashed:password1"},
		{"too long", 1, strings.Repeat("x", 21), domain.ErrInvalidInput, 1, "hashed:password1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alice := passwordUser(1, "alice@example.com", "password1")
			alice.EmailVerifiedAt = nil
			f := newAuthFixture(alice)
			alice.Version = tt.version

			if _, err := f.svc.SetPassword(context.Background(), alice, tt.password); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			stored := f.users.users[1]
			if stored.Version != tt.wantVersion || *stored.Password != tt.wantHash || stored.EmailVerifiedAt != nil {
				t.Fatalf("stored = %+v, want version %d, hash %q and the email still unverified", stored, tt.wantVersion, tt.wantHash)
			}
		})
	}
}

func TestRevokeSessions(t *testing.T) {
	alice := passwordUser(1, "alice@example.com", "password1")
	f := newAuthFixture(alice)

	if err := f.svc.RevokeSessions(context.Background(), 1); err != nil {
		t.Fatalf("RevokeSessions: %v", err)
	}
	stored := f.users.users[1]
	if stored.Version != 2 || *stored.Password != *alice.Password {
		t.Fatalf("stored = %+v, want version 2 and the password unchanged", stored)
	}
	if err := f.svc.RevokeSessions(context.Background(), 2); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown user err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestDeleteUser(t *testing.T) {
	alice := domain.User{Id: 7, Name: "Alice", Email: "alice@example.com", Image: "https://example.com/alice.png", EmailVerifiedAt: new(now), Version: 3, CreatedAt: now}
	f := newAuthFixture(alice)
	f.identities.identities = []domain.UserIdentity{{Id: 1, UserId: 7, Provider: domain.GOOGLE, ProviderSubject: "google-123"}}

	deleted, err := f.svc.DeleteUser(context.Background(), 7)
	if err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if !deleted.IsDeleted || deleted.Version != 4 || deleted.Name != "Alice" || deleted.Email != "alice@example.com" || deleted.Image != alice.Image {
		t.Fatalf("deleted = %+v, want a soft-deleted user at version 4 that keeps its name, email and image", deleted)
	}
	if !f.identities.identities[0].IsDeleted {
		t.Fatal("identity kept, want it deleted")
	}
	if _, err := f.svc.GetActiveUser(context.Background(), 7); !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("GetActiveUser err = %v, want %v", err, domain.ErrInvalidToken)
	}
	if _, err := f.svc.DeleteUser(context.Background(), 7); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second delete err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestDeleteUser_GoogleSignInCreatesNewAccount(t *testing.T) {
	f := newAuthFixture(domain.User{Id: 7, Name: "Alice", Email: "alice@example.com", EmailVerifiedAt: new(now), CreatedAt: now})
	f.identities.identities = []domain.UserIdentity{{Id: 1, UserId: 7, Provider: domain.GOOGLE, ProviderSubject: "google-123"}}
	if _, err := f.svc.DeleteUser(context.Background(), 7); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}

	user, organization, err := f.svc.ResolveExternalIdentity(context.Background(), googleIdentity())
	if err != nil {
		t.Fatalf("ResolveExternalIdentity: %v", err)
	}
	if user.Id == 7 || user.IsDeleted || user.Email != "alice@example.com" {
		t.Fatalf("user = %+v, want a new account with the same email", user)
	}
	if organization == nil {
		t.Fatal("organization = nil, want a new personal organization")
	}
	if len(f.identities.identities) != 2 || f.identities.identities[1].UserId != user.Id || f.identities.identities[1].IsDeleted {
		t.Fatalf("identities = %+v, want a new one linked to user %d", f.identities.identities, user.Id)
	}
}

func TestUpdateProfile(t *testing.T) {
	longImage := "https://cdn.example.com/" + strings.Repeat("a", 2024)
	tests := []struct {
		name      string
		command   domain.UpdateProfileCommand
		wantName  string
		wantImage string
	}{
		{"trims the name and the picture", domain.UpdateProfileCommand{Name: "  Asha Rao ", Image: " https://cdn.example.com/a.png "}, "Asha Rao", "https://cdn.example.com/a.png"},
		{"picture of 2048 characters", domain.UpdateProfileCommand{Name: "Alice", Image: longImage}, "Alice", longImage},
		{"blank picture becomes the initials", domain.UpdateProfileCommand{Name: "Asha Rao", Image: " "}, "Asha Rao", generatedImage("Asha Rao")},
		{"initials follow a rename", domain.UpdateProfileCommand{CurrentName: "Alice", Name: "Asha Rao", Image: generatedImage("Alice")}, "Asha Rao", generatedImage("Asha Rao")},
		{"Google picture survives a rename", domain.UpdateProfileCommand{CurrentName: "Alice", Name: "Asha Rao", Image: "https://lh3.googleusercontent.com/a/x"}, "Asha Rao", "https://lh3.googleusercontent.com/a/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAuthFixture(passwordUser(1, "alice@example.com", "password1"))
			tt.command.UserId = 1

			if _, err := f.svc.UpdateProfile(context.Background(), tt.command); err != nil {
				t.Fatalf("UpdateProfile: %v", err)
			}
			if stored := f.users.users[1]; stored.Name != tt.wantName || stored.Image != tt.wantImage {
				t.Fatalf("stored = %+v, want name %q and image %q", stored, tt.wantName, tt.wantImage)
			}
		})
	}
}

func TestUpdateProfile_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		command domain.UpdateProfileCommand
	}{
		{"blank name", domain.UpdateProfileCommand{Name: " "}},
		{"name over 255 characters", domain.UpdateProfileCommand{Name: strings.Repeat("é", 256)}},
		{"http picture", domain.UpdateProfileCommand{Name: "Alice", Image: "http://cdn.example.com/a.png"}},
		{"relative picture", domain.UpdateProfileCommand{Name: "Alice", Image: "/a.png"}},
		{"picture without a host", domain.UpdateProfileCommand{Name: "Alice", Image: "https:///a.png"}},
		{"script picture", domain.UpdateProfileCommand{Name: "Alice", Image: "javascript:alert(1)"}},
		{"picture over 2048 characters", domain.UpdateProfileCommand{Name: "Alice", Image: "https://cdn.example.com/" + strings.Repeat("a", 2025)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alice := passwordUser(1, "alice@example.com", "password1")
			f := newAuthFixture(alice)
			tt.command.UserId = 1

			if _, err := f.svc.UpdateProfile(context.Background(), tt.command); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if stored := f.users.users[1]; stored.Name != alice.Name || stored.Image != alice.Image {
				t.Fatalf("stored = %+v, want the profile unchanged", stored)
			}
		})
	}
}

func TestUpdateProfile_UnknownUser(t *testing.T) {
	_, err := newAuthFixture().svc.UpdateProfile(context.Background(), domain.UpdateProfileCommand{UserId: 1, Name: "Alice"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want %v", err, domain.ErrNotFound)
	}
}
