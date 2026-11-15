package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeApiKeys struct {
	apiKeys         map[uint64]domain.ApiKey
	scopes          []addedScopes
	deletedProjects []uint64
	byHash          map[string]domain.AuthenticatedApiKey
	marked          []markedUse
	markErr         error
}

type addedScopes struct {
	apiKeyId  uint64
	actionIds []uint64
	createdBy uint64
	createdAt time.Time
}

type markedUse struct {
	id             uint64
	usedAt         time.Time
	lastUsedBefore time.Time
}

func (f *fakeApiKeys) Create(_ context.Context, apiKey domain.ApiKey) (domain.ApiKey, error) {
	apiKey.Id = uint64(len(f.apiKeys) + 1)
	f.apiKeys[apiKey.Id] = apiKey
	return apiKey, nil
}

func (f *fakeApiKeys) AddScopes(_ context.Context, apiKeyId uint64, actionIds []uint64, createdBy uint64, createdAt time.Time) error {
	f.scopes = append(f.scopes, addedScopes{apiKeyId: apiKeyId, actionIds: actionIds, createdBy: createdBy, createdAt: createdAt})
	return nil
}

func (f *fakeApiKeys) FindByProject(context.Context, uint64, domain.PageRequest) (domain.Page[domain.ScopedApiKey], error) {
	return domain.Page[domain.ScopedApiKey]{}, nil
}

func (f *fakeApiKeys) FindById(_ context.Context, projectId uint64, id uint64) (domain.ScopedApiKey, error) {
	apiKey, ok := f.apiKeys[id]
	if !ok || apiKey.IsDeleted || apiKey.ProjectId != projectId {
		return domain.ScopedApiKey{}, domain.ErrNotFound
	}
	return domain.ScopedApiKey{Id: apiKey.Id, ProjectId: apiKey.ProjectId, Name: apiKey.Name, KeyPrefix: apiKey.KeyPrefix, ExpiresAt: apiKey.ExpiresAt}, nil
}

func (f *fakeApiKeys) FindByHash(_ context.Context, keyHash string) (domain.AuthenticatedApiKey, error) {
	apiKey, ok := f.byHash[keyHash]
	if !ok {
		return domain.AuthenticatedApiKey{}, domain.ErrNotFound
	}
	return apiKey, nil
}

func (f *fakeApiKeys) MarkUsed(_ context.Context, id uint64, usedAt time.Time, lastUsedBefore time.Time) error {
	f.marked = append(f.marked, markedUse{id: id, usedAt: usedAt, lastUsedBefore: lastUsedBefore})
	return f.markErr
}

func (f *fakeApiKeys) Delete(_ context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.ApiKey, error) {
	apiKey, ok := f.apiKeys[id]
	if !ok || apiKey.IsDeleted || apiKey.ProjectId != projectId {
		return domain.ApiKey{}, domain.ErrNotFound
	}
	apiKey.IsDeleted, apiKey.UpdatedBy = true, &deletedBy
	f.apiKeys[id] = apiKey
	return apiKey, nil
}

func (f *fakeApiKeys) DeleteByProjects(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

type apiKeyFixture struct {
	svc     *ApiKeyDomainService
	apiKeys *fakeApiKeys
}

func newApiKeyFixture() apiKeyFixture {
	f := apiKeyFixture{
		apiKeys: &fakeApiKeys{apiKeys: map[uint64]domain.ApiKey{}, byHash: map[string]domain.AuthenticatedApiKey{}},
	}
	actions := fakeActions{
		{Id: 1, Name: domain.ProjectRead},
		{Id: 4, Name: domain.EnvironmentCreate},
		{Id: 15, Name: domain.FlagUpdate},
	}
	f.svc = NewApiKeyDomainService(f.apiKeys, actions)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestCreateApiKey(t *testing.T) {
	f := newApiKeyFixture()
	expiresAt := now.Add(24 * time.Hour)
	command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, Name: "  checkout-api ", ActionIds: []uint64{4, 1, 15}, ExpiresAt: &expiresAt}

	apiKey, key, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !strings.HasPrefix(key, "bcn_") || len(key) != 30 {
		t.Fatalf("key = %q, want bcn_ and 26 more characters", key)
	}
	stored := f.apiKeys.apiKeys[apiKey.Id]
	if stored.KeyHash != hashToken(key) || stored.KeyPrefix != key[:8] || apiKey.KeyPrefix != key[:8] {
		t.Fatalf("stored = %+v, want the hash and prefix of %q", stored, key)
	}
	if stored.Name != "checkout-api" || stored.ProjectId != 5 || stored.CreatedBy != 3 || !stored.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("stored = %+v, want checkout-api in project 5 by user 3, expiring at %v", stored, expiresAt)
	}
	want := []addedScopes{{apiKeyId: apiKey.Id, actionIds: []uint64{4, 1, 15}, createdBy: 3, createdAt: now}}
	if !reflect.DeepEqual(f.apiKeys.scopes, want) {
		t.Fatalf("scopes = %+v, want one insert of %+v", f.apiKeys.scopes, want)
	}
}

func TestCreateApiKey_Rejected(t *testing.T) {
	past := now.Add(-time.Minute)
	tests := []struct {
		name      string
		keyName   string
		actionIds []uint64
		expiresAt *time.Time
	}{
		{"blank name", "  ", []uint64{1}, nil},
		{"long name", strings.Repeat("a", 256), []uint64{1}, nil},
		{"expires now", "ci", []uint64{1}, &now},
		{"expired", "ci", []uint64{1}, &past},
		{"unknown action", "ci", []uint64{1, 99}, nil},
		{"repeated action", "ci", []uint64{1, 4, 1}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newApiKeyFixture()
			command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, Name: tt.keyName, ActionIds: tt.actionIds, ExpiresAt: tt.expiresAt}
			_, _, err := f.svc.Create(context.Background(), command)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
			if len(f.apiKeys.apiKeys) != 0 {
				t.Fatalf("stored %d keys, want none", len(f.apiKeys.apiKeys))
			}
		})
	}
}

func TestAuthenticateApiKey(t *testing.T) {
	key := "bcn_k3vqzbxr7y2mabcdefghijklmn"
	recently := now.Add(-30 * time.Second)
	aMinuteAgo := now.Add(-time.Minute)
	past := now.Add(-time.Second)
	later := now.Add(time.Hour)
	tests := []struct {
		name   string
		apiKey *domain.AuthenticatedApiKey
		want   string
		marked bool
	}{
		{"never used", &domain.AuthenticatedApiKey{Id: 12, ProjectKey: "k5"}, "", true},
		{"used within a minute", &domain.AuthenticatedApiKey{Id: 12, ProjectKey: "k5", LastUsedAt: &recently}, "", false},
		{"used a minute ago", &domain.AuthenticatedApiKey{Id: 12, ProjectKey: "k5", LastUsedAt: &aMinuteAgo}, "", true},
		{"expiring later", &domain.AuthenticatedApiKey{Id: 12, ProjectKey: "k5", ExpiresAt: &later}, "", true},
		{"unknown", nil, "invalid or expired token: unknown API key", false},
		{"revoked", &domain.AuthenticatedApiKey{Id: 12, IsDeleted: true}, "invalid or expired token: API key was revoked", false},
		{"expired", &domain.AuthenticatedApiKey{Id: 12, ExpiresAt: &past}, "invalid or expired token: API key is expired", false},
		{"expiring now", &domain.AuthenticatedApiKey{Id: 12, ExpiresAt: &now}, "invalid or expired token: API key is expired", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newApiKeyFixture()
			if tt.apiKey != nil {
				f.apiKeys.byHash[hashToken(key)] = *tt.apiKey
			}
			got, err := f.svc.Authenticate(context.Background(), key)
			if tt.want != "" {
				if !errors.Is(err, domain.ErrInvalidToken) || err.Error() != tt.want {
					t.Fatalf("err = %v, want %q", err, tt.want)
				}
			} else if err != nil || got.Id != 12 {
				t.Fatalf("Authenticate = %+v, %v, want key 12", got, err)
			}
			want := []markedUse(nil)
			if tt.marked {
				want = []markedUse{{id: 12, usedAt: now, lastUsedBefore: now.Add(-time.Minute)}}
			}
			if !slices.Equal(f.apiKeys.marked, want) {
				t.Fatalf("marked = %+v, want %+v", f.apiKeys.marked, want)
			}
		})
	}
}

func TestAuthenticateApiKey_MarkFails(t *testing.T) {
	f := newApiKeyFixture()
	key := "bcn_k3vqzbxr7y2mabcdefghijklmn"
	f.apiKeys.byHash[hashToken(key)] = domain.AuthenticatedApiKey{Id: 12}
	f.apiKeys.markErr = errors.New("connection reset")
	if got, err := f.svc.Authenticate(context.Background(), key); err != nil || got.Id != 12 {
		t.Fatalf("Authenticate = %+v, %v, want key 12 despite the failed mark", got, err)
	}
}

func TestRevokeApiKey(t *testing.T) {
	f := newApiKeyFixture()
	f.apiKeys.apiKeys[1] = domain.ApiKey{Id: 1, ProjectId: 5, Name: "ci"}
	f.apiKeys.apiKeys[2] = domain.ApiKey{Id: 2, ProjectId: 6, Name: "ci"}

	revoked, err := f.svc.Revoke(context.Background(), domain.RevokeApiKeyCommand{UserId: 3, ProjectId: 5, ApiKeyId: 1})
	if err != nil || revoked.Id != 1 || revoked.Name != "ci" {
		t.Fatalf("Revoke = %+v, %v, want key 1", revoked, err)
	}
	if revoked := f.apiKeys.apiKeys[1]; !revoked.IsDeleted || *revoked.UpdatedBy != 3 {
		t.Fatalf("key = %+v, want it deleted by user 3", revoked)
	}

	for _, id := range []uint64{1, 2} {
		_, err := f.svc.Revoke(context.Background(), domain.RevokeApiKeyCommand{UserId: 3, ProjectId: 5, ApiKeyId: id})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Revoke key %d err = %v, want %v", id, err, domain.ErrNotFound)
		}
	}
}
