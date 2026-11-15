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

const releaseRoleId uint64 = 20

type roleFixture struct {
	svc      *RoleDomainService
	roles    *fakeRoles
	policies *fakePolicies
}

func newRoleFixture() roleFixture {
	f := roleFixture{roles: builtInRoles(), policies: newPolicyFixture().policies}
	f.roles.roles = append(f.roles.roles,
		domain.Role{Id: releaseRoleId, ProjectId: new(uint64(5)), Name: "Release manager", Version: 1},
		domain.Role{Id: 21, ProjectId: new(uint64(6)), Name: "Auditor", Version: 1},
	)
	f.roles.policies[releaseRoleId] = []uint64{2}
	f.svc = NewRoleDomainService(f.roles, f.policies)
	f.svc.now = func() time.Time { return now }
	return f
}

func numberedIds(count int) []uint64 {
	ids := make([]uint64, 0, count)
	for i := range count {
		ids = append(ids, uint64(i+1))
	}
	return ids
}

func TestListRoles(t *testing.T) {
	f := newRoleFixture()
	roles, err := f.svc.List(context.Background(), domain.ListRolesQuery{ProjectId: 5})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var ids []uint64
	for _, role := range roles.Items {
		ids = append(ids, role.Id)
	}
	if !slices.Equal(ids, []uint64{ownerRoleId, editorRoleId, viewerRoleId, releaseRoleId}) {
		t.Fatalf("roles = %v, want the built-ins and project 5's", ids)
	}
}

func TestCreateRole(t *testing.T) {
	tests := []struct {
		name      string
		policyIds []uint64
	}{
		{"with built-in and project policies", []uint64{2, 10}},
		{"without policies", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newRoleFixture()
			command := domain.CreateRoleCommand{UserId: 3, ProjectId: 5, Name: " Releasers ", Description: new("Ship flags"), PolicyIds: tt.policyIds}

			role, err := f.svc.Create(context.Background(), command)
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			stored := f.roles.roles[len(f.roles.roles)-1]
			want := domain.Role{Id: role.Id, ProjectId: new(uint64(5)), Name: "Releasers", Description: new("Ship flags"), CreatedBy: new(uint64(3)), CreatedAt: now}
			if !reflect.DeepEqual(stored, want) {
				t.Fatalf("stored = %+v, want %+v", stored, want)
			}
			if !slices.Equal(f.roles.policies[role.Id], tt.policyIds) || len(role.Policies) != len(tt.policyIds) {
				t.Fatalf("policies = %v, returned %+v, want %v", f.roles.policies[role.Id], role.Policies, tt.policyIds)
			}
		})
	}
}

func TestCreateRole_Rejected(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		policyIds []uint64
		want      error
	}{
		{"blank name", " ", nil, domain.ErrInvalidInput},
		{"a built-in's name", "owner", nil, domain.ErrRoleNameTaken},
		{"a project role's name", "RELEASE MANAGER", nil, domain.ErrRoleNameTaken},
		{"unknown policy", "Releasers", []uint64{2, 99}, domain.ErrInvalidInput},
		{"another project's policy", "Releasers", []uint64{11}, domain.ErrInvalidInput},
		{"repeated policy", "Releasers", []uint64{2, 2}, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newRoleFixture()
			before := len(f.roles.roles)
			command := domain.CreateRoleCommand{UserId: 3, ProjectId: 5, Name: tt.input, PolicyIds: tt.policyIds}
			if _, err := f.svc.Create(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.roles.roles) != before {
				t.Fatalf("stored %d roles, want %d", len(f.roles.roles), before)
			}
		})
	}
}

func TestUpdateRole(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"rename", "Release managers"},
		{"keep the name", "release manager"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newRoleFixture()
			command := domain.UpdateRoleCommand{UserId: 4, ProjectId: 5, RoleId: releaseRoleId, Version: 1, Name: tt.input, PolicyIds: []uint64{3}}

			role, err := f.svc.Update(context.Background(), command)
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			if role.Id != releaseRoleId || role.Name != tt.input || role.Version != 2 {
				t.Fatalf("role = %+v, want role %d named %q at version 2", role, releaseRoleId, tt.input)
			}
			if !slices.Equal(f.roles.policies[releaseRoleId], []uint64{3}) {
				t.Fatalf("policies = %v, want [3]", f.roles.policies[releaseRoleId])
			}
		})
	}
}

func TestUpdateRole_Rejected(t *testing.T) {
	tests := []struct {
		name      string
		roleId    uint64
		version   uint64
		input     string
		policyIds []uint64
		want      error
	}{
		{"built-in", editorRoleId, 1, "Editors", nil, domain.ErrForbidden},
		{"another project's", 21, 1, "Auditors", nil, domain.ErrNotFound},
		{"stale version", releaseRoleId, 2, "Release managers", nil, domain.ErrRoleChanged},
		{"a built-in's name", releaseRoleId, 1, "Viewer", nil, domain.ErrRoleNameTaken},
		{"unknown policy", releaseRoleId, 1, "Release manager", []uint64{99}, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newRoleFixture()
			before := slices.Clone(f.roles.roles)
			command := domain.UpdateRoleCommand{UserId: 4, ProjectId: 5, RoleId: tt.roleId, Version: tt.version, Name: tt.input, PolicyIds: tt.policyIds}
			if _, err := f.svc.Update(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(f.roles.roles, before) || !slices.Equal(f.roles.policies[releaseRoleId], []uint64{2}) {
				t.Fatalf("roles = %+v, policies = %v, want them unchanged", f.roles.roles, f.roles.policies[releaseRoleId])
			}
		})
	}
}

func TestDeleteRole(t *testing.T) {
	f := newRoleFixture()
	deleted, err := f.svc.Delete(context.Background(), domain.DeleteRoleCommand{UserId: 3, ProjectId: 5, RoleId: releaseRoleId})
	if err != nil || deleted.Id != releaseRoleId || deleted.Name != "Release manager" {
		t.Fatalf("Delete = %+v, %v, want the release manager role", deleted, err)
	}
	if !slices.Equal(f.roles.deleted, []uint64{releaseRoleId}) || !f.roles.inUseAt.Equal(now) {
		t.Fatalf("deleted = %v, checked use at %v, want [%d] checked now", f.roles.deleted, f.roles.inUseAt, releaseRoleId)
	}
}

func TestDeleteRole_Rejected(t *testing.T) {
	tests := []struct {
		name   string
		roleId uint64
		inUse  bool
		want   error
	}{
		{"in use", releaseRoleId, true, domain.ErrRoleInUse},
		{"built-in", viewerRoleId, false, domain.ErrForbidden},
		{"another project's", 21, false, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newRoleFixture()
			f.roles.inUse[tt.roleId] = tt.inUse
			_, err := f.svc.Delete(context.Background(), domain.DeleteRoleCommand{UserId: 3, ProjectId: 5, RoleId: tt.roleId})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.roles.deleted) != 0 {
				t.Fatalf("deleted = %v, want none", f.roles.deleted)
			}
		})
	}
}

func TestIdLists_Capped(t *testing.T) {
	tests := []struct {
		name string
		call func() error
		want string
	}{
		{"role create", func() error {
			command := domain.CreateRoleCommand{UserId: 3, ProjectId: 5, Name: "Releasers", PolicyIds: numberedIds(maxRolePolicies + 1)}
			_, err := newRoleFixture().svc.Create(context.Background(), command)
			return err
		}, "a role has at most 10 policies"},
		{"role update", func() error {
			command := domain.UpdateRoleCommand{UserId: 4, ProjectId: 5, RoleId: releaseRoleId, Version: 1, Name: "Release manager", PolicyIds: numberedIds(maxRolePolicies + 1)}
			_, err := newRoleFixture().svc.Update(context.Background(), command)
			return err
		}, "a role has at most 10 policies"},
		{"member roles", func() error {
			command := domain.SetMemberRolesCommand{UserId: 3, ProjectId: 5, MemberId: 9, Version: 1, RoleIds: numberedIds(maxMemberRoles + 1)}
			_, err := newMemberFixture(member(3, ownerRoleId), member(9, editorRoleId)).svc.SetRoles(context.Background(), command)
			return err
		}, "a member has at most 10 roles"},
		{"API key actions", func() error {
			command := domain.CreateApiKeyCommand{UserId: 3, ProjectId: 5, Name: "ci", ActionIds: numberedIds(len(domain.ActionResourceTypes) + 1)}
			_, _, err := newApiKeyFixture().svc.Create(context.Background(), command)
			return err
		}, "action_ids holds at most"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, domain.ErrInvalidInput) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %v saying %q", err, domain.ErrInvalidInput, tt.want)
			}
		})
	}
}
