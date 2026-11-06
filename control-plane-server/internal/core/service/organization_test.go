package service

import (
	"context"
	"encoding/base64"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeOrganizations struct {
	organizations        map[uint64]domain.Organization
	members              []domain.OrganizationMember
	nextId               uint64
	locked               bool
	deletedMembers       [][3]uint64
	deletedOrganizations []uint64
	changeAfterRead      map[uint64]domain.OrganizationRole
}

func newFakeOrganizations() *fakeOrganizations {
	return &fakeOrganizations{organizations: map[uint64]domain.Organization{}}
}

func (f *fakeOrganizations) addMember(organizationId uint64, userId uint64, role domain.OrganizationRole) {
	f.members = append(f.members, domain.OrganizationMember{Id: uint64(len(f.members) + 1), OrganizationId: organizationId, UserId: userId, Role: role})
}

func (f *fakeOrganizations) Create(_ context.Context, organization domain.Organization) (domain.Organization, error) {
	f.nextId++
	organization.Id = f.nextId
	f.organizations[organization.Id] = organization
	return organization, nil
}

func (f *fakeOrganizations) FindById(_ context.Context, id uint64) (domain.Organization, error) {
	organization, ok := f.organizations[id]
	if !ok || organization.IsDeleted {
		return domain.Organization{}, domain.ErrNotFound
	}
	return organization, nil
}

func (f *fakeOrganizations) FindByKey(_ context.Context, key string) (domain.Organization, error) {
	for _, organization := range f.organizations {
		if organization.Key == key && !organization.IsDeleted {
			return organization, nil
		}
	}
	return domain.Organization{}, domain.ErrNotFound
}

func (f *fakeOrganizations) FindByUser(_ context.Context, userId uint64, _ domain.PageRequest) (domain.Page[domain.OrganizationWithRole], error) {
	organizations := []domain.OrganizationWithRole{}
	for _, member := range f.members {
		if !member.IsDeleted && member.UserId == userId {
			organization := f.organizations[member.OrganizationId]
			organizations = append(organizations, domain.OrganizationWithRole{Id: organization.Id, Key: organization.Key, Name: organization.Name, Role: member.Role})
		}
	}
	return domain.Page[domain.OrganizationWithRole]{Items: organizations}, nil
}

func (f *fakeOrganizations) Update(ctx context.Context, organization domain.Organization) (domain.Organization, error) {
	stored, err := f.FindById(ctx, organization.Id)
	if err != nil {
		return domain.Organization{}, err
	}
	stored.Name, stored.UpdatedBy = organization.Name, organization.UpdatedBy
	f.organizations[organization.Id] = stored
	return stored, nil
}

func (f *fakeOrganizations) Delete(ctx context.Context, id uint64, deletedBy uint64) (domain.Organization, error) {
	stored, err := f.FindById(ctx, id)
	if err != nil {
		return domain.Organization{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.organizations[id] = stored
	return stored, nil
}

func (f *fakeOrganizations) CreateMember(ctx context.Context, member domain.OrganizationMember) error {
	if _, err := f.FindMember(ctx, member.OrganizationId, member.UserId); err == nil {
		return domain.ErrAlreadyOrganizationMember
	}
	member.Id = uint64(len(f.members) + 1)
	f.members = append(f.members, member)
	return nil
}

func (f *fakeOrganizations) CreateMemberIfAbsent(ctx context.Context, member domain.OrganizationMember) (bool, error) {
	if _, err := f.FindMember(ctx, member.OrganizationId, member.UserId); err == nil {
		return false, nil
	}
	return true, f.CreateMember(ctx, member)
}

func (f *fakeOrganizations) FindMember(_ context.Context, organizationId uint64, userId uint64) (domain.OrganizationMember, error) {
	for i, member := range f.members {
		if !member.IsDeleted && member.OrganizationId == organizationId && member.UserId == userId {
			if role, ok := f.changeAfterRead[userId]; ok {
				f.members[i].Role = role
				delete(f.changeAfterRead, userId)
			}
			return member, nil
		}
	}
	return domain.OrganizationMember{}, domain.ErrNotFound
}

func (f *fakeOrganizations) FindMembers(context.Context, uint64, domain.PageRequest) (domain.Page[domain.OrganizationMemberWithUser], error) {
	return domain.Page[domain.OrganizationMemberWithUser]{}, nil
}

func (f *fakeOrganizations) LockOwners(_ context.Context, organizationId uint64) ([]domain.OrganizationMember, error) {
	f.locked = true
	var owners []domain.OrganizationMember
	for _, member := range f.members {
		if !member.IsDeleted && member.OrganizationId == organizationId && member.Role == domain.OWNER {
			owners = append(owners, member)
		}
	}
	return owners, nil
}

func (f *fakeOrganizations) LockOwnersByUser(_ context.Context, userId uint64) ([]domain.OrganizationMember, error) {
	f.locked = true
	owned := map[uint64]bool{}
	for _, member := range f.members {
		if !member.IsDeleted && member.UserId == userId && member.Role == domain.OWNER {
			owned[member.OrganizationId] = true
		}
	}
	var owners []domain.OrganizationMember
	for _, member := range f.members {
		if !member.IsDeleted && owned[member.OrganizationId] && member.Role == domain.OWNER {
			owners = append(owners, member)
		}
	}
	return owners, nil
}

func (f *fakeOrganizations) FindMembershipsByUser(_ context.Context, userId uint64) ([]domain.OrganizationMember, error) {
	memberships := []domain.OrganizationMember{}
	for _, member := range f.members {
		if !member.IsDeleted && member.UserId == userId {
			memberships = append(memberships, member)
		}
	}
	return memberships, nil
}

func (f *fakeOrganizations) FindSoleOwnedByUser(context.Context, uint64) ([]domain.OrganizationWithCounts, error) {
	return []domain.OrganizationWithCounts{}, nil
}

func (f *fakeOrganizations) SetMemberRole(_ context.Context, organizationId uint64, userId uint64, current domain.OrganizationRole, role domain.OrganizationRole, updatedBy uint64) (domain.OrganizationMemberWithUser, error) {
	for i, member := range f.members {
		if !member.IsDeleted && member.OrganizationId == organizationId && member.UserId == userId && member.Role == current {
			f.members[i].Role, f.members[i].UpdatedBy = role, &updatedBy
			return domain.OrganizationMemberWithUser{UserId: userId, Role: role}, nil
		}
	}
	return domain.OrganizationMemberWithUser{}, domain.ErrNotFound
}

func (f *fakeOrganizations) DeleteMember(_ context.Context, organizationId uint64, userId uint64, role domain.OrganizationRole, deletedBy uint64) (domain.OrganizationMemberWithUser, error) {
	for i, member := range f.members {
		if !member.IsDeleted && member.OrganizationId == organizationId && member.UserId == userId && member.Role == role {
			f.members[i].IsDeleted = true
			f.deletedMembers = append(f.deletedMembers, [3]uint64{organizationId, userId, deletedBy})
			return domain.OrganizationMemberWithUser{UserId: userId, Role: member.Role}, nil
		}
	}
	return domain.OrganizationMemberWithUser{}, domain.ErrNotFound
}

func (f *fakeOrganizations) DeleteMembers(_ context.Context, organizationId uint64, _ uint64) error {
	f.deletedOrganizations = append(f.deletedOrganizations, organizationId)
	return nil
}

func (f *fakeOrganizations) roleOf(userId uint64) domain.OrganizationRole {
	member, _ := f.FindMember(context.Background(), 4, userId)
	return member.Role
}

type organizationFixture struct {
	svc           *OrganizationDomainService
	organizations *fakeOrganizations
	invitations   *fakeOrganizationInvitations
}

func newOrganizationFixture() organizationFixture {
	f := organizationFixture{organizations: newFakeOrganizations(), invitations: newFakeOrganizationInvitations()}
	f.svc = NewOrganizationDomainService(f.organizations, f.invitations)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestCreateOrganization(t *testing.T) {
	f := newOrganizationFixture()
	organization, err := f.svc.Create(context.Background(), domain.CreateOrganizationCommand{UserId: 3, Name: "  Acme "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if organization.Id == 0 || organization.Name != "Acme" || organization.CreatedBy != 3 || !organization.CreatedAt.Equal(now) {
		t.Fatalf("organization = %+v, want the trimmed name created by user 3", organization)
	}
	if key, err := base64.RawURLEncoding.DecodeString(organization.Key); err != nil || len(key) != 16 {
		t.Fatalf("key = %q, want a 16-byte UUID as unpadded base64url", organization.Key)
	}
	owner := domain.OrganizationMember{Id: 1, OrganizationId: organization.Id, UserId: 3, Role: domain.OWNER, CreatedBy: 3, CreatedAt: now}
	if !reflect.DeepEqual(f.organizations.members, []domain.OrganizationMember{owner}) {
		t.Fatalf("members = %+v, want [%+v]", f.organizations.members, owner)
	}
}

func TestCreateOrganization_Invalid(t *testing.T) {
	for _, name := range []string{"  ", strings.Repeat("x", 256)} {
		f := newOrganizationFixture()
		_, err := f.svc.Create(context.Background(), domain.CreateOrganizationCommand{UserId: 3, Name: name})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("name %q err = %v, want %v", name, err, domain.ErrInvalidInput)
		}
		if len(f.organizations.organizations) != 0 || len(f.organizations.members) != 0 {
			t.Fatalf("created %d organizations and %d members, want none", len(f.organizations.organizations), len(f.organizations.members))
		}
	}
}

func TestUpdateOrganization(t *testing.T) {
	f := newOrganizationFixture()
	created, _ := f.svc.Create(context.Background(), domain.CreateOrganizationCommand{UserId: 3, Name: "Acme"})

	updated, err := f.svc.Update(context.Background(), domain.UpdateOrganizationCommand{UserId: 4, OrganizationId: created.Id, Name: " Acme Inc "})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Acme Inc" || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the trimmed name updated by user 4", updated)
	}
}

func TestDeleteOrganization(t *testing.T) {
	f := newOrganizationFixture()
	organization, _ := f.svc.Create(context.Background(), domain.CreateOrganizationCommand{UserId: 3, Name: "Acme"})

	deleted, err := f.svc.Delete(context.Background(), domain.DeleteOrganizationCommand{UserId: 3, OrganizationId: organization.Id})
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if deleted.Id != organization.Id || deleted.Name != "Acme" {
		t.Fatalf("deleted = %+v, want organization %d named Acme", deleted, organization.Id)
	}
	if !f.organizations.organizations[organization.Id].IsDeleted {
		t.Fatalf("organization = %+v, want it deleted", f.organizations.organizations[organization.Id])
	}
	if !slices.Equal(f.organizations.deletedOrganizations, []uint64{organization.Id}) || !slices.Equal(f.invitations.deletedOrganizations, []uint64{organization.Id}) {
		t.Fatalf("deleted members of %v and invitations of %v, want [%d]", f.organizations.deletedOrganizations, f.invitations.deletedOrganizations, organization.Id)
	}

	_, err = f.svc.Delete(context.Background(), domain.DeleteOrganizationCommand{UserId: 3, OrganizationId: organization.Id})
	if !errors.Is(err, domain.ErrNotFound) || len(f.organizations.deletedOrganizations) != 1 {
		t.Fatalf("second Delete = %v, want %v and no new delete", err, domain.ErrNotFound)
	}
}

func TestValidateOrganizationRole(t *testing.T) {
	for _, role := range []domain.OrganizationRole{domain.OWNER, domain.ADMIN, domain.MEMBER} {
		if err := validateOrganizationRole(role); err != nil {
			t.Fatalf("%s: %v, want accepted", role, err)
		}
	}
	for _, role := range []domain.OrganizationRole{"", "owner", "EDITOR"} {
		if err := validateOrganizationRole(role); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("%q: %v, want %v", role, err, domain.ErrInvalidInput)
		}
	}
}
