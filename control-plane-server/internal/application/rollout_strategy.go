package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type RolloutStrategyApplicationService struct {
	strategies *service.RolloutStrategyDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewRolloutStrategyApplicationService(strategies *service.RolloutStrategyDomainService, audit *service.AuditDomainService, transactor port.Transactor) *RolloutStrategyApplicationService {
	return &RolloutStrategyApplicationService{strategies: strategies, audit: audit, transactor: transactor}
}

func (s *RolloutStrategyApplicationService) ListRolloutStrategies(ctx context.Context, query domain.ListRolloutStrategiesQuery) (domain.Page[domain.RolloutStrategy], error) {
	return s.strategies.List(ctx, query)
}

func (s *RolloutStrategyApplicationService) CreateRolloutStrategy(ctx context.Context, command domain.CreateRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	var strategy domain.RolloutStrategy
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		strategy, err = s.strategies.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditRolloutStrategyCreated, strategy.Id, strategy.Name, command.UserId)
	})
	if err != nil {
		return domain.RolloutStrategy{}, err
	}
	slog.InfoContext(ctx, "Created rollout strategy", "project_id", command.ProjectId, "strategy_id", strategy.Id)
	return strategy, nil
}

func (s *RolloutStrategyApplicationService) UpdateRolloutStrategy(ctx context.Context, command domain.UpdateRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	var strategy domain.RolloutStrategy
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		strategy, err = s.strategies.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditRolloutStrategyUpdated, strategy.Id, strategy.Name, command.UserId)
	})
	if err != nil {
		return domain.RolloutStrategy{}, err
	}
	slog.InfoContext(ctx, "Updated rollout strategy", "project_id", command.ProjectId, "strategy_id", strategy.Id, "version", strategy.Version)
	return strategy, nil
}

func (s *RolloutStrategyApplicationService) DeleteRolloutStrategy(ctx context.Context, command domain.DeleteRolloutStrategyCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		strategy, err := s.strategies.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditRolloutStrategyDeleted, strategy.Id, strategy.Name, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted rollout strategy", "project_id", command.ProjectId, "strategy_id", command.StrategyId)
	return nil
}
