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

const maxRolePolicies = 10

type RoleDomainService struct {
	roles    port.RoleRepository
	policies port.PolicyRepository
	now      func() time.Time
}

func NewRoleDomainService(roles port.RoleRepository, policies port.PolicyRepository) *RoleDomainService {
	return &RoleDomainService{roles: roles, policies: policies, now: time.Now}
}

func (s *RoleDomainService) List(ctx context.Context, query domain.ListRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	return s.roles.FindByProject(ctx, query.ProjectId, query.Page)
}

func (s *RoleDomainService) Create(ctx context.Context, command domain.CreateRoleCommand) (domain.RoleWithPolicies, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := s.checkNameFree(ctx, command.ProjectId, 0, name); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := s.checkPolicies(ctx, command.ProjectId, command.PolicyIds); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	now := s.now()
	role, err := s.roles.Create(ctx, domain.Role{
		ProjectId:   &command.ProjectId,
		Name:        name,
		Description: command.Description,
		CreatedBy:   &command.UserId,
		CreatedAt:   now,
	})
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := s.roles.SetPolicies(ctx, role.Id, command.PolicyIds, command.UserId, now); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	return s.roles.FindById(ctx, command.ProjectId, role.Id)
}

func (s *RoleDomainService) Update(ctx context.Context, command domain.UpdateRoleCommand) (domain.RoleWithPolicies, error) {
	role, err := s.findCustomRole(ctx, command.ProjectId, command.RoleId)
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if role.Version != command.Version {
		return domain.RoleWithPolicies{}, domain.ErrRoleChanged
	}
	name, err := validateName(command.Name)
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := s.checkNameFree(ctx, command.ProjectId, command.RoleId, name); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := s.checkPolicies(ctx, command.ProjectId, command.PolicyIds); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	_, err = s.roles.Update(ctx, domain.Role{
		Id:          command.RoleId,
		ProjectId:   &command.ProjectId,
		Name:        name,
		Description: command.Description,
		Version:     command.Version,
		UpdatedBy:   &command.UserId,
	})
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	if err := s.roles.SetPolicies(ctx, command.RoleId, command.PolicyIds, command.UserId, s.now()); err != nil {
		return domain.RoleWithPolicies{}, err
	}
	return s.roles.FindById(ctx, command.ProjectId, command.RoleId)
}

func (s *RoleDomainService) Delete(ctx context.Context, command domain.DeleteRoleCommand) (domain.Role, error) {
	role, err := s.findCustomRole(ctx, command.ProjectId, command.RoleId)
	if err != nil {
		return domain.Role{}, err
	}
	inUse, err := s.roles.IsInUse(ctx, command.RoleId, s.now())
	if err != nil {
		return domain.Role{}, err
	}
	if inUse {
		return domain.Role{}, domain.ErrRoleInUse
	}
	if err := s.roles.Delete(ctx, command.RoleId, command.UserId); err != nil {
		return domain.Role{}, err
	}
	return role, nil
}

func (s *RoleDomainService) findCustomRole(ctx context.Context, projectId uint64, roleId uint64) (domain.Role, error) {
	roles, err := s.roles.FindByIds(ctx, projectId, []uint64{roleId})
	if err != nil {
		return domain.Role{}, err
	}
	if len(roles) == 0 {
		return domain.Role{}, domain.ErrNotFound
	}
	role := roles[0]
	if role.ProjectId == nil {
		return domain.Role{}, fmt.Errorf("%w: built-in roles are read-only", domain.ErrForbidden)
	}
	return role, nil
}

func (s *RoleDomainService) checkNameFree(ctx context.Context, projectId uint64, roleId uint64, name string) error {
	existing, err := s.roles.FindByName(ctx, projectId, name)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return nil
	case err != nil:
		return err
	case existing.Id != roleId:
		return domain.ErrRoleNameTaken
	}
	return nil
}

func (s *RoleDomainService) checkPolicies(ctx context.Context, projectId uint64, policyIds []uint64) error {
	if len(policyIds) > maxRolePolicies {
		return fmt.Errorf("%w: a role has at most %d policies", domain.ErrInvalidInput, maxRolePolicies)
	}
	if err := checkIds(policyIds, "policy"); err != nil {
		return err
	}
	policies, err := s.policies.FindByIds(ctx, projectId, policyIds)
	if err != nil {
		return err
	}
	found := make([]uint64, 0, len(policies))
	for _, policy := range policies {
		found = append(found, policy.Id)
	}
	return checkFound(policyIds, found, "policy")
}

func checkIds[T comparable](ids []T, kind string) error {
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return fmt.Errorf("%w: %s %v is listed more than once", domain.ErrInvalidInput, kind, id)
		}
	}
	return nil
}

func checkFound[T comparable](ids []T, found []T, kind string) error {
	for _, id := range ids {
		if !slices.Contains(found, id) {
			return fmt.Errorf("%w: unknown %s %v", domain.ErrInvalidInput, kind, id)
		}
	}
	return nil
}
