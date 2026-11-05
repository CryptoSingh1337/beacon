package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeUserApiKeys struct {
	apiKeys      []domain.UserApiKey
	err          error
	listedUserId uint64
	revoked      [2]uint64
	revokedAll   uint64
}

func (f *fakeUserApiKeys) Create(_ context.Context, apiKey domain.UserApiKey) (domain.UserApiKey, error) {
	if f.err != nil {
		return domain.UserApiKey{}, f.err
	}
	apiKey.Id = uint64(len(f.apiKeys) + 1)
	f.apiKeys = append(f.apiKeys, apiKey)
	return apiKey, nil
}

func (f *fakeUserApiKeys) FindByUser(_ context.Context, userId uint64, _ domain.PageRequest) (domain.Page[domain.UserApiKey], error) {
	f.listedUserId = userId
	return domain.Page[domain.UserApiKey]{Items: f.apiKeys}, f.err
}

func (f *fakeUserApiKeys) Delete(_ context.Context, userId uint64, id uint64) (domain.UserApiKey, error) {
	f.revoked = [2]uint64{userId, id}
	return domain.UserApiKey{}, f.err
}

func (f *fakeUserApiKeys) DeleteByUser(_ context.Context, userId uint64) error {
	f.revokedAll = userId
	return f.err
}

func TestCreateUserApiKey(t *testing.T) {
	repo := &fakeUserApiKeys{}
	svc := NewUserApiKeyDomainService(repo)
	svc.now = func() time.Time { return now }
	expiresAt := now.Add(time.Hour)
	command := domain.CreateUserApiKeyCommand{UserId: 3, Name: "  my-automation  ", ExpiresAt: &expiresAt}
	apiKey, key, err := svc.Create(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^bcn_u_[a-z2-7]{26}$`).MatchString(key) {
		t.Fatalf("key = %q, want a personal prefix and 26 random base32 characters", key)
	}
	stored := repo.apiKeys[0]
	if stored.KeyHash != hashToken(key) || len(stored.KeyHash) != 64 || stored.KeyPrefix != key[:10] {
		t.Fatalf("stored key = %+v, want hash and display prefix only", stored)
	}
	if apiKey.Id != stored.Id || stored.UserId != 3 || stored.Name != "my-automation" ||
		!stored.CreatedAt.Equal(now) || stored.ExpiresAt == nil || !stored.ExpiresAt.Equal(expiresAt) || stored.LastUsedAt != nil || stored.IsDeleted {
		t.Fatalf("key = %+v", stored)
	}
	command.ExpiresAt = nil
	second, secondKey, err := svc.Create(context.Background(), command)
	if err != nil || second.ExpiresAt != nil || secondKey == key || second.KeyHash == apiKey.KeyHash {
		t.Fatalf("second Create = %+v, %v; want a different key with no expiry", second, err)
	}
}

func TestCreateUserApiKey_Rejected(t *testing.T) {
	past := now.Add(-time.Minute)
	for _, tt := range []struct {
		name      string
		keyName   string
		expiresAt *time.Time
	}{
		{"missing name", "", nil},
		{"blank name", "  ", nil},
		{"long name", strings.Repeat("a", 256), nil},
		{"expires now", "ci", &now},
		{"expired", "ci", &past},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserApiKeys{}
			svc := NewUserApiKeyDomainService(repo)
			svc.now = func() time.Time { return now }
			_, key, err := svc.Create(context.Background(), domain.CreateUserApiKeyCommand{UserId: 3, Name: tt.keyName, ExpiresAt: tt.expiresAt})
			if !errors.Is(err, domain.ErrInvalidInput) || key != "" || len(repo.apiKeys) != 0 {
				t.Fatalf("Create = %q, %v; stored %d keys", key, err, len(repo.apiKeys))
			}
		})
	}
}

func TestUserApiKeyRepositoryErrors(t *testing.T) {
	boom := errors.New("database unavailable")
	repo := &fakeUserApiKeys{err: boom}
	svc := NewUserApiKeyDomainService(repo)
	if _, key, err := svc.Create(context.Background(), domain.CreateUserApiKeyCommand{UserId: 3, Name: "ci"}); !errors.Is(err, boom) || key != "" {
		t.Fatalf("Create = %q, %v; want no secret and repository error", key, err)
	}
	if _, err := svc.List(context.Background(), domain.ListUserApiKeysQuery{UserId: 3}); !errors.Is(err, boom) || repo.listedUserId != 3 {
		t.Fatalf("List err = %v, user = %d", err, repo.listedUserId)
	}
	if err := svc.Revoke(context.Background(), domain.RevokeUserApiKeyCommand{UserId: 3, ApiKeyId: 7}); !errors.Is(err, boom) || repo.revoked != [2]uint64{3, 7} {
		t.Fatalf("Revoke err = %v, args = %v", err, repo.revoked)
	}
}

func TestRevokeAllUserApiKeys(t *testing.T) {
	repo := &fakeUserApiKeys{}
	svc := NewUserApiKeyDomainService(repo)
	if err := svc.RevokeAll(context.Background(), 3); err != nil || repo.revokedAll != 3 {
		t.Fatalf("RevokeAll err = %v, user = %d, want user 3's keys revoked", err, repo.revokedAll)
	}
}
