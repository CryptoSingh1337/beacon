package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type MemberDomainService struct {
	access port.AccessRepository
	roles  port.RoleRepository
	now    func() time.Time
}

func NewMemberDomainService(access port.AccessRepository, roles port.RoleRepository) *MemberDomainService {
	return &MemberDomainService{access: access, roles: roles, now: time.Now}
}

func (s *MemberDomainService) List(ctx context.Context, query domain.ListMembersQuery) ([]domain.Member, error) {
	return s.access.FindMembers(ctx, query.ProjectId)
}

func (s *MemberDomainService) SetRoles(ctx context.Context, command domain.SetMemberRolesCommand) (domain.Member, error) {
	if len(command.RoleIds) == 0 {
		return domain.Member{}, fmt.Errorf("%w: a member needs at least one role", domain.ErrInvalidInput)
	}
	if err := checkIds(command.RoleIds, "role"); err != nil {
		return domain.Member{}, err
	}
	member, err := s.access.FindProjectMember(ctx, command.ProjectId, command.MemberId)
	if err != nil {
		return domain.Member{}, err
	}
	roles, err := s.roles.FindByIdsForShare(ctx, command.ProjectId, command.RoleIds)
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
	if !slices.ContainsFunc(roles, isOwnerRole) {
		if err := s.keepAnOwner(ctx, command.ProjectId, command.MemberId); err != nil {
			return domain.Member{}, err
		}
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
	if _, err := s.access.SetMemberPolicy(ctx, command.ProjectId, command.MemberId, &command.Document, command.UserId); err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) RemovePolicy(ctx context.Context, command domain.RemoveMemberPolicyCommand) (domain.Member, error) {
	if _, err := s.access.SetMemberPolicy(ctx, command.ProjectId, command.MemberId, nil, command.UserId); err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) Remove(ctx context.Context, command domain.RemoveMemberCommand) error {
	if _, err := s.access.FindProjectMember(ctx, command.ProjectId, command.MemberId); err != nil {
		return err
	}
	owners, err := s.access.LockProjectOwners(ctx, command.ProjectId)
	if err != nil {
		return err
	}
	isOwner := func(userId uint64) bool {
		return slices.ContainsFunc(owners, func(owner domain.ProjectMember) bool { return owner.UserId == userId })
	}
	if isOwner(command.MemberId) {
		if command.UserId != command.MemberId && !isOwner(command.UserId) {
			return fmt.Errorf("%w: only owners can remove an owner", domain.ErrForbidden)
		}
		if len(owners) == 1 {
			return domain.ErrLastOwner
		}
	}
	return s.access.DeleteMember(ctx, command.ProjectId, command.MemberId, command.UserId)
}

func (s *MemberDomainService) keepAnOwner(ctx context.Context, projectId uint64, memberId uint64) error {
	owners, err := s.access.LockProjectOwners(ctx, projectId)
	if err != nil {
		return err
	}
	if len(owners) == 1 && owners[0].UserId == memberId {
		return domain.ErrLastOwner
	}
	return nil
}

func isOwnerRole(role domain.Role) bool {
	return role.ProjectId == nil && role.Name == domain.OwnerRole
}
