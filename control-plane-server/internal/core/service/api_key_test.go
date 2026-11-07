package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeApiKeys struct {
	apiKeys         map[uint64]domain.ApiKey
	scopes          []domain.ApiKeyScope
	deletedProjects []uint64
	byHash          map[string]domain.AuthenticatedApiKey
	marked          []markedUse
	markErr         error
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

func (f *fakeApiKeys) AddScope(_ context.Context, scope domain.ApiKeyScope) (domain.ApiKeyScope, error) {
	scope.Id = uint64(len(f.scopes) + 1)
	f.scopes = append(f.scopes, scope)
	return scope, nil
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

func (f *fakeApiKeys) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type apiKeyFixture struct {
	svc          *ApiKeyDomainService
	apiKeys      *fakeApiKeys
	access       domain.Access
	environments *fakeEnvironments
}

func newApiKeyFixture(documents ...domain.PolicyDocument) apiKeyFixture {
	f := apiKeyFixture{
		apiKeys: &fakeApiKeys{apiKeys: map[uint64]domain.ApiKey{}, byHash: map[string]domain.AuthenticatedApiKey{}},
		access:  domain.Access{ProjectId: 5, ProjectKey: "k5", Documents: documents},
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{
			1: {Id: 1, ProjectId: 5, Key: "production"},
			2: {Id: 2, ProjectId: 5, Key: "staging"},
			3: {Id: 3, ProjectId: 6, Key: "qa"},
		}},
	}
	actions := fakeActions{
		{Id: 1, Name: domain.ProjectRead},
		{Id: 2, Name: domain.ProjectUpdate},
		{Id: 4, Name: domain.EnvironmentCreate},
		{Id: 13, Name: domain.EnvironmentRead},
		{Id: 15, Name: domain.FlagUpdate},
		{Id: 16, Name: domain.FlagDelete},
	}
	f.svc = NewApiKeyDomainService(f.apiKeys, actions, f.environments)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestCreateApiKey(t *testing.T) {
	f := newApiKeyFixture(editorDocument())
	expiresAt := now.Add(24 * time.Hour)
	command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Access: f.access, Name: "  checkout-api ", ActionIds: []uint64{4, 1, 15}, ExpiresAt: &expiresAt}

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
	var scopes []uint64
	for _, scope := range f.apiKeys.scopes {
		if scope.ApiKeyId != apiKey.Id || scope.CreatedBy != 3 {
			t.Fatalf("scope = %+v, want key %d created by user 3", scope, apiKey.Id)
		}
		scopes = append(scopes, scope.ActionId)
	}
	if !slices.Equal(scopes, []uint64{4, 1, 15}) {
		t.Fatalf("scopes = %v, want [4 1 15]", scopes)
	}
}

func TestCreateApiKey_Rejected(t *testing.T) {
	past := now.Add(-time.Minute)
	tests := []struct {
		name      string
		keyName   string
		actionIds []uint64
		expiresAt *time.Time
		want      error
	}{
		{"blank name", "  ", []uint64{1}, nil, domain.ErrInvalidInput},
		{"long name", strings.Repeat("a", 256), []uint64{1}, nil, domain.ErrInvalidInput},
		{"expires now", "ci", []uint64{1}, &now, domain.ErrInvalidInput},
		{"expired", "ci", []uint64{1}, &past, domain.ErrInvalidInput},
		{"unknown action", "ci", []uint64{1, 99}, nil, domain.ErrInvalidInput},
		{"repeated action", "ci", []uint64{1, 4, 1}, nil, domain.ErrInvalidInput},
		{"a project action the creator lacks", "ci", []uint64{1, 2}, nil, domain.ErrForbidden},
		{"an environment action the creator lacks", "ci", []uint64{13, 16}, nil, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newApiKeyFixture(editorDocument())
			command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Access: f.access, Name: tt.keyName, ActionIds: tt.actionIds, ExpiresAt: tt.expiresAt}
			_, _, err := f.svc.Create(context.Background(), command)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.apiKeys.apiKeys) != 0 {
				t.Fatalf("stored %d keys, want none", len(f.apiKeys.apiKeys))
			}
		})
	}
}

func TestCreateApiKey_EnvironmentScopes(t *testing.T) {
	updateIn := func(resource string) domain.PolicyDocument {
		return document(statement(domain.ALLOW, domain.FlagUpdate, resource))
	}
	tests := []struct {
		name         string
		documents    []domain.PolicyDocument
		environments bool
		want         error
	}{
		{"allowed in every environment", []domain.PolicyDocument{updateIn("project/*")}, true, nil},
		{"allowed in every environment of a project without any", []domain.PolicyDocument{updateIn("project/k5/environment/*")}, false, nil},
		{"denied in one environment", []domain.PolicyDocument{updateIn("project/*"), document(statement(domain.DENY, domain.FlagUpdate, "project/*/environment/production"))}, true, domain.ErrForbidden},
		{"allowed in each current environment only", []domain.PolicyDocument{updateIn("project/k5/environment/production"), updateIn("project/k5/environment/staging")}, true, domain.ErrForbidden},
		{"allowed in one environment of a project without any", []domain.PolicyDocument{updateIn("project/k5/environment/staging")}, false, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newApiKeyFixture(tt.documents...)
			if !tt.environments {
				delete(f.environments.environments, 1)
				delete(f.environments.environments, 2)
			}
			command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Access: f.access, Name: "ci", ActionIds: []uint64{15}}
			_, _, err := f.svc.Create(context.Background(), command)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCreateApiKey_WithAnApiKey(t *testing.T) {
	keyAccess := apiKeyAccess(domain.AuthenticatedApiKey{Id: 12, ProjectId: 5, ProjectKey: "k5", Scopes: []string{domain.ProjectRead, domain.EnvironmentRead}})
	tests := []struct {
		name      string
		actionIds []uint64
		want      error
	}{
		{"within its scopes", []uint64{1, 13}, nil},
		{"a project action outside them", []uint64{1, 2}, domain.ErrForbidden},
		{"an environment action outside them", []uint64{13, 15}, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newApiKeyFixture(fullDocument())
			command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, ProjectKey: "k5", Access: keyAccess, Name: "ci", ActionIds: tt.actionIds}
			if _, _, err := f.svc.Create(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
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
