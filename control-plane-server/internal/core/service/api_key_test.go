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

func (f *fakeApiKeys) FindByProject(context.Context, uint64) ([]domain.ScopedApiKey, error) {
	return nil, nil
}

func (f *fakeApiKeys) FindById(_ context.Context, projectId uint64, id uint64) (domain.ScopedApiKey, error) {
	apiKey, ok := f.apiKeys[id]
	if !ok || apiKey.IsDeleted || apiKey.ProjectId != projectId {
		return domain.ScopedApiKey{}, domain.ErrNotFound
	}
	return domain.ScopedApiKey{Id: apiKey.Id, ProjectId: apiKey.ProjectId, Name: apiKey.Name, KeyPrefix: apiKey.KeyPrefix, ExpiresAt: apiKey.ExpiresAt}, nil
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
	svc     *ApiKeyDomainService
	apiKeys *fakeApiKeys
	access  *fakeAccess
}

func newApiKeyFixture(grants []domain.Grant) apiKeyFixture {
	f := apiKeyFixture{apiKeys: &fakeApiKeys{apiKeys: map[uint64]domain.ApiKey{}}, access: &fakeAccess{grants: grants}}
	permissions := fakePermissions{{Id: 1, Name: domain.ProjectRead}, {Id: 4, Name: domain.EnvironmentCreate}, {Id: 8, Name: domain.MemberUpdate}}
	f.svc = NewApiKeyDomainService(f.apiKeys, f.access, permissions)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestCreateApiKey(t *testing.T) {
	f := newApiKeyFixture(named(domain.EditorRole, role(domain.PROJECT, editor)))
	expiresAt := now.Add(24 * time.Hour)
	command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, Name: "  checkout-api ", PermissionIds: []uint64{4, 1}, ExpiresAt: &expiresAt}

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
		scopes = append(scopes, scope.PermissionId)
	}
	if !slices.Equal(scopes, []uint64{4, 1}) {
		t.Fatalf("scopes = %v, want [4 1]", scopes)
	}
	if f.access.findArgs != [3]uint64{3, 5, 0} {
		t.Fatalf("grants loaded for %v, want user 3 on project 5", f.access.findArgs)
	}
}

func TestCreateApiKey_Rejected(t *testing.T) {
	past := now.Add(-time.Minute)
	tests := []struct {
		name          string
		keyName       string
		permissionIds []uint64
		expiresAt     *time.Time
		want          error
	}{
		{"blank name", "  ", []uint64{1}, nil, domain.ErrInvalidInput},
		{"long name", strings.Repeat("a", 256), []uint64{1}, nil, domain.ErrInvalidInput},
		{"expires now", "ci", []uint64{1}, &now, domain.ErrInvalidInput},
		{"expired", "ci", []uint64{1}, &past, domain.ErrInvalidInput},
		{"unknown permission", "ci", []uint64{1, 99}, nil, domain.ErrInvalidInput},
		{"repeated permission", "ci", []uint64{1, 4, 1}, nil, domain.ErrInvalidInput},
		{"a permission the creator lacks", "ci", []uint64{1, 8}, nil, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newApiKeyFixture(named(domain.EditorRole, role(domain.PROJECT, editor)))
			command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, Name: tt.keyName, PermissionIds: tt.permissionIds, ExpiresAt: tt.expiresAt}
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

func TestRevokeApiKey(t *testing.T) {
	f := newApiKeyFixture(nil)
	f.apiKeys.apiKeys[1] = domain.ApiKey{Id: 1, ProjectId: 5, Name: "ci"}
	f.apiKeys.apiKeys[2] = domain.ApiKey{Id: 2, ProjectId: 6, Name: "ci"}

	if err := f.svc.Revoke(context.Background(), domain.RevokeApiKeyCommand{UserId: 3, ProjectId: 5, ApiKeyId: 1}); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if revoked := f.apiKeys.apiKeys[1]; !revoked.IsDeleted || *revoked.UpdatedBy != 3 {
		t.Fatalf("key = %+v, want it deleted by user 3", revoked)
	}

	for _, id := range []uint64{1, 2} {
		err := f.svc.Revoke(context.Background(), domain.RevokeApiKeyCommand{UserId: 3, ProjectId: 5, ApiKeyId: id})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Revoke key %d err = %v, want %v", id, err, domain.ErrNotFound)
		}
	}
}
