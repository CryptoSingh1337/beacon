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

type MemberDomainService struct {
	access      port.AccessRepository
	roles       port.RoleRepository
	permissions port.PermissionRepository
	now         func() time.Time
}

func NewMemberDomainService(access port.AccessRepository, roles port.RoleRepository, permissions port.PermissionRepository) *MemberDomainService {
	return &MemberDomainService{access: access, roles: roles, permissions: permissions, now: time.Now}
}

func (s *MemberDomainService) List(ctx context.Context, query domain.ListMembersQuery) ([]domain.Member, error) {
	return s.access.FindMembers(ctx, query.ProjectId)
}

func (s *MemberDomainService) UpdateRole(ctx context.Context, command domain.UpdateMemberRoleCommand) (domain.Member, error) {
	role, err := s.roles.FindByName(ctx, command.Role)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Member{}, fmt.Errorf("%w: unknown role", domain.ErrInvalidInput)
	}
	if err != nil {
		return domain.Member{}, err
	}
	if role.Name != domain.OwnerRole {
		if err := s.keepAnOwner(ctx, command.ProjectId, command.MemberId); err != nil {
			return domain.Member{}, err
		}
	}
	_, err = s.access.UpdateRole(ctx, domain.UserSubjectRole{
		UserId:      command.MemberId,
		RoleId:      role.Id,
		SubjectId:   command.ProjectId,
		SubjectType: domain.PROJECT,
		UpdatedBy:   &command.UserId,
	})
	if err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) Remove(ctx context.Context, command domain.RemoveMemberCommand) error {
	if _, err := s.access.FindRole(ctx, command.MemberId, domain.PROJECT, command.ProjectId); err != nil {
		return err
	}
	if err := s.keepAnOwner(ctx, command.ProjectId, command.MemberId); err != nil {
		return err
	}
	return s.access.DeleteMemberAccess(ctx, command.ProjectId, command.MemberId, command.UserId)
}

func (s *MemberDomainService) AddPermissions(ctx context.Context, command domain.AddMemberPermissionsCommand) (domain.Member, error) {
	if err := s.checkOverrides(ctx, command.Overrides); err != nil {
		return domain.Member{}, err
	}
	if _, err := s.access.FindRole(ctx, command.MemberId, domain.PROJECT, command.ProjectId); err != nil {
		return domain.Member{}, err
	}
	now := s.now()
	for _, override := range command.Overrides {
		_, err := s.access.SetOverride(ctx, domain.UserPermissionOverride{
			UserId:       command.MemberId,
			PermissionId: override.PermissionId,
			Effect:       override.Effect,
			SubjectType:  domain.PROJECT,
			SubjectId:    command.ProjectId,
			CreatedBy:    command.UserId,
			CreatedAt:    now,
		})
		if err != nil {
			return domain.Member{}, err
		}
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) RemovePermissions(ctx context.Context, command domain.RemoveMemberPermissionsCommand) (domain.Member, error) {
	if _, err := s.access.FindRole(ctx, command.MemberId, domain.PROJECT, command.ProjectId); err != nil {
		return domain.Member{}, err
	}
	err := s.access.DeleteOverrides(ctx, command.MemberId, domain.PROJECT, command.ProjectId, command.PermissionIds, command.UserId)
	if err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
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

func (s *MemberDomainService) checkOverrides(ctx context.Context, overrides []domain.PermissionOverride) error {
	permissions, err := s.permissions.FindAll(ctx)
	if err != nil {
		return err
	}
	seen := map[uint64]bool{}
	for _, override := range overrides {
		known := slices.ContainsFunc(permissions, func(p domain.Permission) bool { return p.Id == override.PermissionId })
		switch {
		case !known:
			return fmt.Errorf("%w: unknown permission %d", domain.ErrInvalidInput, override.PermissionId)
		case seen[override.PermissionId]:
			return fmt.Errorf("%w: permission %d is listed more than once", domain.ErrInvalidInput, override.PermissionId)
		case override.Effect != domain.ALLOW && override.Effect != domain.DENY:
			return fmt.Errorf("%w: effect must be %s or %s", domain.ErrInvalidInput, domain.ALLOW, domain.DENY)
		}
		seen[override.PermissionId] = true
	}
	return nil
}
