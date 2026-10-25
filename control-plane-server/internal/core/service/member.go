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
	access       port.AccessRepository
	roles        port.RoleRepository
	permissions  port.PermissionRepository
	environments port.EnvironmentRepository
	now          func() time.Time
}

func NewMemberDomainService(access port.AccessRepository, roles port.RoleRepository, permissions port.PermissionRepository, environments port.EnvironmentRepository) *MemberDomainService {
	return &MemberDomainService{access: access, roles: roles, permissions: permissions, environments: environments, now: time.Now}
}

func (s *MemberDomainService) List(ctx context.Context, query domain.ListMembersQuery) ([]domain.Member, error) {
	return s.access.FindMembers(ctx, query.ProjectId)
}

func (s *MemberDomainService) UpdateRole(ctx context.Context, command domain.UpdateMemberRoleCommand) (domain.Member, error) {
	role, err := findRoleByName(ctx, s.roles, command.Role)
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
	if err := s.checkOverrides(ctx, command.Overrides, domain.PROJECT); err != nil {
		return domain.Member{}, err
	}
	if _, err := s.access.FindRole(ctx, command.MemberId, domain.PROJECT, command.ProjectId); err != nil {
		return domain.Member{}, err
	}
	if err := s.setOverrides(ctx, command.UserId, command.MemberId, domain.PROJECT, command.ProjectId, command.Overrides); err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) RemovePermissions(ctx context.Context, command domain.RemoveMemberPermissionsCommand) (domain.Member, error) {
	err := s.access.DeleteOverrides(ctx, command.MemberId, domain.PROJECT, command.ProjectId, command.PermissionIds, command.UserId)
	if err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) SetEnvironmentRole(ctx context.Context, command domain.SetMemberEnvironmentRoleCommand) (domain.Member, error) {
	if command.Role != domain.EditorRole && command.Role != domain.ViewerRole {
		return domain.Member{}, fmt.Errorf("%w: environment role must be %s or %s", domain.ErrInvalidInput, domain.EditorRole, domain.ViewerRole)
	}
	role, err := findRoleByName(ctx, s.roles, command.Role)
	if err != nil {
		return domain.Member{}, err
	}
	if err := s.checkEnvironmentMember(ctx, command.ProjectId, command.EnvironmentId, command.MemberId); err != nil {
		return domain.Member{}, err
	}
	_, err = s.access.SetRole(ctx, domain.UserSubjectRole{
		UserId:      command.MemberId,
		RoleId:      role.Id,
		SubjectId:   command.EnvironmentId,
		SubjectType: domain.ENVIRONMENT,
		CreatedBy:   command.UserId,
		CreatedAt:   s.now(),
	})
	if err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) RemoveEnvironmentRole(ctx context.Context, command domain.RemoveMemberEnvironmentRoleCommand) (domain.Member, error) {
	if err := s.checkEnvironmentMember(ctx, command.ProjectId, command.EnvironmentId, command.MemberId); err != nil {
		return domain.Member{}, err
	}
	if err := s.access.DeleteRole(ctx, command.MemberId, domain.ENVIRONMENT, command.EnvironmentId, command.UserId); err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) AddEnvironmentPermissions(ctx context.Context, command domain.AddMemberEnvironmentPermissionsCommand) (domain.Member, error) {
	if err := s.checkOverrides(ctx, command.Overrides, domain.ENVIRONMENT); err != nil {
		return domain.Member{}, err
	}
	if err := s.checkEnvironmentMember(ctx, command.ProjectId, command.EnvironmentId, command.MemberId); err != nil {
		return domain.Member{}, err
	}
	if err := s.setOverrides(ctx, command.UserId, command.MemberId, domain.ENVIRONMENT, command.EnvironmentId, command.Overrides); err != nil {
		return domain.Member{}, err
	}
	return s.access.FindMember(ctx, command.ProjectId, command.MemberId)
}

func (s *MemberDomainService) RemoveEnvironmentPermissions(ctx context.Context, command domain.RemoveMemberEnvironmentPermissionsCommand) (domain.Member, error) {
	if err := s.checkEnvironmentMember(ctx, command.ProjectId, command.EnvironmentId, command.MemberId); err != nil {
		return domain.Member{}, err
	}
	err := s.access.DeleteOverrides(ctx, command.MemberId, domain.ENVIRONMENT, command.EnvironmentId, command.PermissionIds, command.UserId)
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

func (s *MemberDomainService) checkEnvironmentMember(ctx context.Context, projectId uint64, environmentId uint64, memberId uint64) error {
	if _, err := s.access.FindRole(ctx, memberId, domain.PROJECT, projectId); err != nil {
		return err
	}
	environments, err := s.environments.FindByProject(ctx, projectId)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(environments, func(e domain.Environment) bool { return e.Id == environmentId }) {
		return domain.ErrNotFound
	}
	return nil
}

func (s *MemberDomainService) setOverrides(ctx context.Context, userId uint64, memberId uint64, subjectType domain.SubjectType, subjectId uint64, overrides []domain.PermissionOverride) error {
	now := s.now()
	for _, override := range overrides {
		_, err := s.access.SetOverride(ctx, domain.UserPermissionOverride{
			UserId:       memberId,
			PermissionId: override.PermissionId,
			Effect:       override.Effect,
			SubjectType:  subjectType,
			SubjectId:    subjectId,
			CreatedBy:    userId,
			CreatedAt:    now,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *MemberDomainService) checkOverrides(ctx context.Context, overrides []domain.PermissionOverride, subjectType domain.SubjectType) error {
	permissions, err := s.permissions.FindAll(ctx)
	if err != nil {
		return err
	}
	seen := map[uint64]bool{}
	for _, override := range overrides {
		index := slices.IndexFunc(permissions, func(p domain.Permission) bool { return p.Id == override.PermissionId })
		switch {
		case index < 0:
			return fmt.Errorf("%w: unknown permission %d", domain.ErrInvalidInput, override.PermissionId)
		case seen[override.PermissionId]:
			return fmt.Errorf("%w: permission %d is listed more than once", domain.ErrInvalidInput, override.PermissionId)
		case override.Effect != domain.ALLOW && override.Effect != domain.DENY:
			return fmt.Errorf("%w: effect must be %s or %s", domain.ErrInvalidInput, domain.ALLOW, domain.DENY)
		case subjectType == domain.ENVIRONMENT && domain.PermissionSubjectType(permissions[index].Name) != domain.ENVIRONMENT:
			return fmt.Errorf("%w: permission %d is a project permission", domain.ErrInvalidInput, override.PermissionId)
		}
		seen[override.PermissionId] = true
	}
	return nil
}
