package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type EnvironmentApplicationService struct {
	environments *service.EnvironmentDomainService
	audit        *service.AuditDomainService
	transactor   port.Transactor
}

func NewEnvironmentApplicationService(environments *service.EnvironmentDomainService, audit *service.AuditDomainService, transactor port.Transactor) *EnvironmentApplicationService {
	return &EnvironmentApplicationService{environments: environments, audit: audit, transactor: transactor}
}

func (s *EnvironmentApplicationService) CreateEnvironment(ctx context.Context, command domain.CreateEnvironmentCommand) (domain.Environment, error) {
	var environment domain.Environment
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		environment, err = s.environments.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditEnvironmentCreated, environment.Id, environment.Name, command.UserId)
	})
	if err != nil {
		return domain.Environment{}, err
	}
	slog.InfoContext(ctx, "Created environment", "project_id", environment.ProjectId, "environment_id", environment.Id, "environment_key", environment.Key)
	return environment, nil
}

func (s *EnvironmentApplicationService) ListEnvironments(ctx context.Context, query domain.ListEnvironmentsQuery) (domain.Page[domain.Environment], error) {
	return s.environments.List(ctx, query)
}

func (s *EnvironmentApplicationService) UpdateEnvironment(ctx context.Context, command domain.UpdateEnvironmentCommand) (domain.Environment, error) {
	var environment domain.Environment
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		environment, err = s.environments.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditEnvironmentUpdated, environment.Id, environment.Name, command.UserId)
	})
	if err != nil {
		return domain.Environment{}, err
	}
	slog.InfoContext(ctx, "Updated environment", "project_id", environment.ProjectId, "environment_id", environment.Id)
	return environment, nil
}

func (s *EnvironmentApplicationService) SetEnvironmentProtection(ctx context.Context, command domain.SetEnvironmentProtectionCommand) (domain.Environment, error) {
	var environment domain.Environment
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var changed bool
		var err error
		environment, changed, err = s.environments.SetProtection(ctx, command)
		if err != nil || !changed {
			return err
		}
		eventType := domain.AuditEnvironmentUnprotected
		if command.Protected {
			eventType = domain.AuditEnvironmentProtected
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, eventType, environment.Id, environment.Name, command.UserId)
	})
	if err != nil {
		return domain.Environment{}, err
	}
	slog.InfoContext(ctx, "Set environment protection", "project_id", command.ProjectId, "environment_id", environment.Id, "protected", environment.Protected)
	return environment, nil
}

func (s *EnvironmentApplicationService) DeleteEnvironment(ctx context.Context, command domain.DeleteEnvironmentCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		environment, err := s.environments.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditEnvironmentDeleted, environment.Id, environment.Name, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted environment", "project_id", command.ProjectId, "environment_id", command.EnvironmentId)
	return nil
}
