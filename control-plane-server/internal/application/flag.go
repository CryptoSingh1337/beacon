package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type FlagApplicationService struct {
	flags *service.FlagDomainService
}

func NewFlagApplicationService(flags *service.FlagDomainService) *FlagApplicationService {
	return &FlagApplicationService{flags: flags}
}

func (s *FlagApplicationService) CreateFlag(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	return s.flags.Create(ctx, command)
}

func (s *FlagApplicationService) ListFlags(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.Flag], error) {
	return s.flags.List(ctx, query)
}

func (s *FlagApplicationService) GetFlag(ctx context.Context, query domain.GetFlagQuery) (domain.Flag, error) {
	return s.flags.Get(ctx, query)
}

func (s *FlagApplicationService) UpdateFlag(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	return s.flags.Update(ctx, command)
}

func (s *FlagApplicationService) ToggleFlag(ctx context.Context, command domain.ToggleFlagCommand) (domain.Flag, error) {
	return s.flags.Toggle(ctx, command)
}

func (s *FlagApplicationService) DeleteFlag(ctx context.Context, command domain.DeleteFlagCommand) error {
	return s.flags.Delete(ctx, command)
}
