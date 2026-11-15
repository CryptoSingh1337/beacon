package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const maxMemberRoles = 10

type MemberDomainService struct {
	access   port.AccessRepository
	roles    port.RoleRepository
	projects port.ProjectRepository
	now      func() time.Time
}

func NewMemberDomainService(access port.AccessRepository, roles port.RoleRepository, projects port.ProjectRepository) *MemberDomainService {
	return &MemberDomainService{access: access, roles: roles, projects: projects, now: time.Now}
}

func (s *MemberDomainService) List(ctx context.Context, query domain.ListMembersQuery) (domain.Page[domain.Member], error) {
	return s.access.FindMembers(ctx, query.ProjectId, query.Page)
}

func (s *MemberDomainService) SetRoles(ctx context.Context, command domain.SetMemberRolesCommand) (domain.Member, error) {
	if len(command.RoleIds) == 0 {
		return domain.Member{}, fmt.Errorf("%w: a member needs at least one role", domain.ErrInvalidInput)
	}
	if len(command.RoleIds) > maxMemberRoles {
		return domain.Member{}, fmt.Errorf("%w: a member has at most %d roles", domain.ErrInvalidInput, maxMemberRoles)
	}
	if err := checkIds(command.RoleIds, "role"); err != nil {
		return domain.Member{}, err
	}
	member, err := s.findMemberAtVersion(ctx, command.ProjectId, command.MemberId, command.Version)
	if err != nil {
		return domain.Member{}, err
	}
	roles, err := s.roles.FindByIds(ctx, command.ProjectId, command.RoleIds)
	if err != nil {
		return domain.Member{}, err
	}
	found := make([]uint64, 0, len(roles))
	for _, role := range roles {
		found = append(found, role.Id)
	}
	if err := checkFound(command.RoleIds, found, "role"); err != nil {
		return domain.Member{}, err
	}
	if !slices.ContainsFunc(roles, func(role domain.Role) bool { return isOwnerRole(role.ProjectId, role.Name) }) {
		owners, err := s.access.FindProjectOwners(ctx, command.ProjectId)
		if err != nil {
			return domain.Member{}, err
		}
		if isLastOwner(owners, command.MemberId) {
			return domain.Member{}, domain.ErrLastOwner
		}
	}
	_, err = s.access.BumpMemberVersion(ctx, command.ProjectId, command.MemberId, command.Version, command.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Member{}, domain.ErrMemberChanged
	}
	if err != nil {
		return domain.Member{}, err
	}
	if err := s.access.SetMemberRoles(ctx, member.Id, command.RoleIds, command.UserId, s.now()); err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) SetPolicy(ctx context.Context, command domain.SetMemberPolicyCommand) (domain.Member, error) {
	if err := validatePolicyDocument(command.Document, command.ProjectKey); err != nil {
		return domain.Member{}, err
	}
	if _, err := s.findMemberAtVersion(ctx, command.ProjectId, command.MemberId, command.Version); err != nil {
		return domain.Member{}, err
	}
	_, err := s.access.SetMemberPolicy(ctx, command.ProjectId, command.MemberId, command.Version, command.Document, command.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Member{}, domain.ErrMemberChanged
	}
	if err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) RemovePolicy(ctx context.Context, command domain.RemoveMemberPolicyCommand) (domain.Member, bool, error) {
	stored, err := s.findMemberAtVersion(ctx, command.ProjectId, command.MemberId, command.Version)
	if err != nil {
		return domain.Member{}, false, err
	}
	removed := stored.Policy != nil
	if removed {
		_, err = s.access.RemoveMemberPolicy(ctx, command.ProjectId, command.MemberId, command.Version, command.UserId)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Member{}, false, domain.ErrMemberChanged
		}
		if err != nil {
			return domain.Member{}, false, err
		}
	}
	member, err := s.access.FindMember(ctx, command.ProjectId, command.MemberId)
	if err != nil {
		return domain.Member{}, false, err
	}
	return member, removed, nil
}

func (s *MemberDomainService) findMemberAtVersion(ctx context.Context, projectId uint64, memberId uint64, version uint64) (domain.ProjectMember, error) {
	member, err := s.access.FindProjectMember(ctx, projectId, memberId)
	if err != nil {
		return domain.ProjectMember{}, err
	}
	if member.Version != version {
		return domain.ProjectMember{}, domain.ErrMemberChanged
	}
	return member, nil
}

func (s *MemberDomainService) Remove(ctx context.Context, command domain.RemoveMemberCommand) (domain.Member, error) {
	member, err := s.access.FindMember(ctx, command.ProjectId, command.MemberId)
	if err != nil {
		return domain.Member{}, err
	}
	owners, err := s.access.FindProjectOwners(ctx, command.ProjectId)
	if err != nil {
		return domain.Member{}, err
	}
	isOwner := slices.ContainsFunc(owners, func(owner domain.ProjectMember) bool { return owner.UserId == command.MemberId })
	if isOwner && command.ByApiKey {
		return domain.Member{}, fmt.Errorf("%w: only owners can remove an owner", domain.ErrForbidden)
	}
	if isOwner && command.UserId != command.MemberId {
		access, err := s.access.FindProjectAccess(ctx, command.UserId, command.ProjectId)
		if err != nil {
			return domain.Member{}, err
		}
		if !access.Owner {
			return domain.Member{}, fmt.Errorf("%w: only owners can remove an owner", domain.ErrForbidden)
		}
	}
	if isLastOwner(owners, command.MemberId) {
		return domain.Member{}, domain.ErrLastOwner
	}
	err = s.access.DeleteMember(ctx, command.ProjectId, command.MemberId, member.Version, command.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Member{}, domain.ErrMemberChanged
	}
	if err != nil {
		return domain.Member{}, err
	}
	return member, nil
}

func (s *MemberDomainService) FindProject(ctx context.Context, projectKey string) (domain.Project, error) {
	return s.projects.FindByKey(ctx, projectKey)
}

func (s *MemberDomainService) Leave(ctx context.Context, userId uint64, projectId uint64) (domain.Member, error) {
	return s.Remove(ctx, domain.RemoveMemberCommand{UserId: userId, ProjectId: projectId, MemberId: userId})
}

func isLastOwner(owners []domain.ProjectMember, memberId uint64) bool {
	return len(owners) == 1 && owners[0].UserId == memberId
}

func isOwnerRole(projectId *uint64, name string) bool {
	return projectId == nil && name == domain.OwnerRole
}
