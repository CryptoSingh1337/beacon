package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type RoleApplicationService struct {
	roles      *service.RoleDomainService
	transactor port.Transactor
}

func NewRoleApplicationService(roles *service.RoleDomainService, transactor port.Transactor) *RoleApplicationService {
	return &RoleApplicationService{roles: roles, transactor: transactor}
}

func (s *RoleApplicationService) ListRoles(ctx context.Context, query domain.ListRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	return s.roles.List(ctx, query)
}

func (s *RoleApplicationService) CreateRole(ctx context.Context, command domain.CreateRoleCommand) (domain.RoleWithPolicies, error) {
	var role domain.RoleWithPolicies
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		role, err = s.roles.Create(ctx, command)
		return err
	})
	return role, err
}

func (s *RoleApplicationService) UpdateRole(ctx context.Context, command domain.UpdateRoleCommand) (domain.RoleWithPolicies, error) {
	var role domain.RoleWithPolicies
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		role, err = s.roles.Update(ctx, command)
		return err
	})
	return role, err
}

func (s *RoleApplicationService) DeleteRole(ctx context.Context, command domain.DeleteRoleCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.roles.Delete(ctx, command)
	})
}
