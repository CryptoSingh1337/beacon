package service

import (
	"context"
	"errors"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type RolloutStrategyDomainService struct {
	strategies port.RolloutStrategyRepository
	attributes port.ContextAttributeRepository
	now        func() time.Time
}

func NewRolloutStrategyDomainService(strategies port.RolloutStrategyRepository, attributes port.ContextAttributeRepository) *RolloutStrategyDomainService {
	return &RolloutStrategyDomainService{strategies: strategies, attributes: attributes, now: time.Now}
}

func (s *RolloutStrategyDomainService) List(ctx context.Context, query domain.ListRolloutStrategiesQuery) (domain.Page[domain.RolloutStrategy], error) {
	return s.strategies.FindPageByProject(ctx, query.ProjectId, query.Page)
}

func (s *RolloutStrategyDomainService) Create(ctx context.Context, command domain.CreateRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.RolloutStrategy{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.RolloutStrategy{}, err
	}
	if err := validateRolloutConfig(ctx, s.attributes, command.ProjectId, command.Type, command.Config, ""); err != nil {
		return domain.RolloutStrategy{}, err
	}
	return s.strategies.Create(ctx, domain.RolloutStrategy{
		ProjectId:   command.ProjectId,
		Name:        name,
		Description: command.Description,
		Type:        command.Type,
		Config:      command.Config,
		Version:     1,
		CreatedBy:   command.UserId,
		CreatedAt:   s.now(),
	})
}

func (s *RolloutStrategyDomainService) Update(ctx context.Context, command domain.UpdateRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	stored, err := s.strategies.FindById(ctx, command.ProjectId, command.StrategyId)
	if err != nil {
		return domain.RolloutStrategy{}, err
	}
	if stored.Version != command.Version {
		return domain.RolloutStrategy{}, domain.ErrRolloutStrategyChanged
	}
	name, err := validateName(command.Name)
	if err != nil {
		return domain.RolloutStrategy{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.RolloutStrategy{}, err
	}
	if err := validateRolloutConfig(ctx, s.attributes, command.ProjectId, command.Type, command.Config, stored.Config.Attribute); err != nil {
		return domain.RolloutStrategy{}, err
	}
	updated, err := s.strategies.Update(ctx, domain.RolloutStrategy{
		Id:          command.StrategyId,
		ProjectId:   command.ProjectId,
		Name:        name,
		Description: command.Description,
		Type:        command.Type,
		Config:      command.Config,
		Version:     command.Version,
		UpdatedBy:   &command.UserId,
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.RolloutStrategy{}, domain.ErrRolloutStrategyChanged
	}
	return updated, err
}

func (s *RolloutStrategyDomainService) Delete(ctx context.Context, command domain.DeleteRolloutStrategyCommand) (domain.RolloutStrategy, error) {
	return s.strategies.Delete(ctx, command.ProjectId, command.StrategyId, command.UserId)
}
