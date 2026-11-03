package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type FlagApplicationService struct {
	flags      *service.FlagDomainService
	transactor port.Transactor
}

func NewFlagApplicationService(flags *service.FlagDomainService, transactor port.Transactor) *FlagApplicationService {
	return &FlagApplicationService{flags: flags, transactor: transactor}
}

func (s *FlagApplicationService) CreateFlag(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	var flag domain.Flag
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		flag, err = s.flags.Create(ctx, command)
		return err
	})
	if err != nil {
		return domain.Flag{}, err
	}
	slog.InfoContext(ctx, "Created flag", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "flag_key", flag.Key)
	return flag, nil
}

func (s *FlagApplicationService) ListFlags(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.Flag], error) {
	return s.flags.List(ctx, query)
}

func (s *FlagApplicationService) ListFlagTags(ctx context.Context, query domain.ListFlagTagsQuery) ([]string, error) {
	return s.flags.ListTags(ctx, query)
}

func (s *FlagApplicationService) GetFlag(ctx context.Context, query domain.GetFlagQuery) (domain.Flag, error) {
	return s.flags.Get(ctx, query)
}

func (s *FlagApplicationService) TestFlag(ctx context.Context, query domain.TestFlagQuery) (domain.FlagTest, error) {
	return s.flags.Test(ctx, query)
}

func (s *FlagApplicationService) UpdateFlag(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	var flag domain.Flag
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		flag, err = s.flags.Update(ctx, command)
		return err
	})
	if err != nil {
		return domain.Flag{}, err
	}
	slog.InfoContext(ctx, "Updated flag", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "version", flag.Version)
	return flag, nil
}

func (s *FlagApplicationService) ListFlagVersions(ctx context.Context, query domain.ListFlagVersionsQuery) (domain.Page[domain.FlagVersionWithAuthor], error) {
	return s.flags.ListVersions(ctx, query)
}

func (s *FlagApplicationService) RestoreFlagVersion(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, error) {
	var flag domain.Flag
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		flag, err = s.flags.Restore(ctx, command)
		return err
	})
	if err != nil {
		return domain.Flag{}, err
	}
	slog.InfoContext(ctx, "Restored flag version", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "restored_version", command.RestoreVersion, "version", flag.Version)
	return flag, nil
}

func (s *FlagApplicationService) PatchFlag(ctx context.Context, command domain.PatchFlagCommand) (domain.Flag, error) {
	flag, err := s.flags.Patch(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	slog.InfoContext(ctx, "Changed flag", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "enabled", flag.Enabled,
		"temporary", flag.Temporary, "tags", flag.Tags)
	return flag, nil
}

func (s *FlagApplicationService) ArchiveFlags(ctx context.Context, command domain.ArchiveFlagsCommand) error {
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.flags.Archive(ctx, command)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Archived flags", "environment_id", command.EnvironmentId, "flag_ids", command.FlagIds)
	return nil
}

func (s *FlagApplicationService) UnarchiveFlags(ctx context.Context, command domain.UnarchiveFlagsCommand) error {
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.flags.Unarchive(ctx, command)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Unarchived flags", "environment_id", command.EnvironmentId, "flag_ids", command.FlagIds)
	return nil
}

func (s *FlagApplicationService) CompareFlags(ctx context.Context, query domain.CompareFlagsQuery) (domain.Page[domain.FlagComparison], error) {
	return s.flags.Compare(ctx, query)
}

func (s *FlagApplicationService) PromoteFlags(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, error) {
	var flags []domain.Flag
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		flags, err = s.flags.Promote(ctx, command)
		return err
	})
	if err != nil {
		return nil, err
	}
	flagIds := make([]uint64, 0, len(flags))
	for _, flag := range flags {
		flagIds = append(flagIds, flag.Id)
	}
	slog.InfoContext(ctx, "Promoted flags", "source_environment_id", command.SourceEnvironmentId, "environment_id", command.EnvironmentId, "flag_ids", flagIds)
	return flags, nil
}

func (s *FlagApplicationService) DeleteFlag(ctx context.Context, command domain.DeleteFlagCommand) error {
	if err := s.flags.Delete(ctx, command); err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted flag", "environment_id", command.EnvironmentId, "flag_id", command.FlagId)
	return nil
}
