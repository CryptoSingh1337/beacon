package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type RoleApplicationService struct {
	roles      *service.RoleDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewRoleApplicationService(roles *service.RoleDomainService, audit *service.AuditDomainService, transactor port.Transactor) *RoleApplicationService {
	return &RoleApplicationService{roles: roles, audit: audit, transactor: transactor}
}

func (s *RoleApplicationService) ListRoles(ctx context.Context, query domain.ListRolesQuery) (domain.Page[domain.RoleWithPolicies], error) {
	return s.roles.List(ctx, query)
}

func (s *RoleApplicationService) CreateRole(ctx context.Context, command domain.CreateRoleCommand) (domain.RoleWithPolicies, error) {
	var role domain.RoleWithPolicies
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		role, err = s.roles.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditRoleCreated, role.Id, role.Name, command.UserId)
	})
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	slog.InfoContext(ctx, "Created role", "project_id", command.ProjectId, "role_id", role.Id, "policy_ids", command.PolicyIds)
	return role, nil
}

func (s *RoleApplicationService) UpdateRole(ctx context.Context, command domain.UpdateRoleCommand) (domain.RoleWithPolicies, error) {
	var role domain.RoleWithPolicies
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		role, err = s.roles.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditRoleUpdated, role.Id, role.Name, command.UserId)
	})
	if err != nil {
		return domain.RoleWithPolicies{}, err
	}
	slog.InfoContext(ctx, "Updated role", "project_id", command.ProjectId, "role_id", role.Id, "policy_ids", command.PolicyIds)
	return role, nil
}

func (s *RoleApplicationService) DeleteRole(ctx context.Context, command domain.DeleteRoleCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		role, err := s.roles.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditRoleDeleted, role.Id, role.Name, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted role", "project_id", command.ProjectId, "role_id", command.RoleId)
	return nil
}
