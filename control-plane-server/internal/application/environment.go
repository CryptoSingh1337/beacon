package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type EnvironmentApplicationService struct {
	environments *service.EnvironmentDomainService
	transactor   port.Transactor
}

func NewEnvironmentApplicationService(environments *service.EnvironmentDomainService, transactor port.Transactor) *EnvironmentApplicationService {
	return &EnvironmentApplicationService{environments: environments, transactor: transactor}
}

func (s *EnvironmentApplicationService) CreateEnvironment(ctx context.Context, command domain.CreateEnvironmentCommand) (domain.Environment, error) {
	return s.environments.Create(ctx, command)
}

func (s *EnvironmentApplicationService) ListEnvironments(ctx context.Context, query domain.ListEnvironmentsQuery) (domain.Page[domain.Environment], error) {
	return s.environments.List(ctx, query)
}

func (s *EnvironmentApplicationService) GetEnvironment(ctx context.Context, query domain.GetEnvironmentQuery) (domain.Environment, error) {
	return s.environments.Get(ctx, query)
}

func (s *EnvironmentApplicationService) UpdateEnvironment(ctx context.Context, command domain.UpdateEnvironmentCommand) (domain.Environment, error) {
	return s.environments.Update(ctx, command)
}

func (s *EnvironmentApplicationService) DeleteEnvironment(ctx context.Context, command domain.DeleteEnvironmentCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.environments.Delete(ctx, command)
	})
}
