package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type FlagApplicationService struct {
	flags          *service.FlagDomainService
	changeRequests *service.ChangeRequestDomainService
	audit          *service.AuditDomainService
	transactor     port.Transactor
	distribution   port.DistributionPlane
}

func NewFlagApplicationService(flags *service.FlagDomainService, changeRequests *service.ChangeRequestDomainService, audit *service.AuditDomainService, transactor port.Transactor, distribution port.DistributionPlane) *FlagApplicationService {
	return &FlagApplicationService{flags: flags, changeRequests: changeRequests, audit: audit, transactor: transactor, distribution: distribution}
}

func (s *FlagApplicationService) publish(ctx context.Context, projectKey string, environmentKey string, flag domain.Flag) {
	if err := s.distribution.PublishFlag(ctx, projectKey, environmentKey, flag); err != nil {
		slog.ErrorContext(ctx, "Failed to publish flag to the distribution plane", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "error", err)
	}
}

func (s *FlagApplicationService) CreateFlag(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	var flag domain.Flag
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			flag, err = s.applyCreate(ctx, command)
			return err
		}
		checked, err := s.flags.CheckCreate(ctx, command)
		if err != nil {
			return err
		}
		segments, err := s.flags.SegmentVersions(ctx, command.ProjectId, checked.SegmentKeys)
		if err != nil {
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagCreate,
			TargetName:    command.Key,
			Change: domain.ChangeRequestChange{
				Key:         command.Key,
				Name:        command.Name,
				Description: command.Description,
				Type:        command.Type,
				Enabled:     &command.Enabled,
				Tags:        command.Tags,
				Temporary:   command.Temporary,
				Rules:       command.Rules,
				Rollout:     command.Rollout,
				StartsAt:    command.StartsAt,
				EndsAt:      command.EndsAt,
				Segments:    segments,
			},
			CreatedBy: command.UserId,
		})
		return err
	})
	if err != nil {
		return domain.Flag{}, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return domain.Flag{}, request, nil
	}
	slog.InfoContext(ctx, "Created flag", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "flag_key", flag.Key)
	s.publish(ctx, command.ProjectKey, command.EnvironmentKey, flag)
	return flag, nil, nil
}

func (s *FlagApplicationService) applyCreate(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	flag, err := s.flags.Create(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	return flag, s.audit.RecordFlagEvent(ctx, command.ProjectId, domain.AuditFlagCreated, flag, command.UserId)
}

func (s *FlagApplicationService) ListFlags(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.FlagSummary], error) {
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

func (s *FlagApplicationService) UpdateFlag(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	var flag domain.Flag
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			flag, err = s.applyUpdate(ctx, command)
			return err
		}
		checked, err := s.flags.CheckUpdate(ctx, command)
		if err != nil {
			return err
		}
		segments, err := s.flags.SegmentVersions(ctx, command.ProjectId, checked.SegmentKeys)
		if err != nil {
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagUpdate,
			TargetName:    checked.Key,
			Change: domain.ChangeRequestChange{
				FlagId:      command.FlagId,
				Version:     command.Version,
				Name:        command.Name,
				Description: command.Description,
				Rules:       command.Rules,
				Rollout:     command.Rollout,
				StartsAt:    &command.StartsAt,
				EndsAt:      command.EndsAt,
				Segments:    segments,
			},
			CreatedBy: command.UserId,
		})
		return err
	})
	if err != nil {
		return domain.Flag{}, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return domain.Flag{}, request, nil
	}
	slog.InfoContext(ctx, "Updated flag", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "version", flag.Version)
	s.publish(ctx, command.ProjectKey, command.EnvironmentKey, flag)
	return flag, nil, nil
}

func (s *FlagApplicationService) applyUpdate(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	flag, err := s.flags.Update(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	return flag, s.audit.RecordFlagEvent(ctx, command.ProjectId, domain.AuditFlagUpdated, flag, command.UserId)
}

func (s *FlagApplicationService) ListFlagVersions(ctx context.Context, query domain.ListFlagVersionsQuery) (domain.Page[domain.FlagVersionWithAuthor], error) {
	return s.flags.ListVersions(ctx, query)
}

func (s *FlagApplicationService) RestoreFlagVersion(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	var flag domain.Flag
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			flag, err = s.applyRestore(ctx, command)
			return err
		}
		checked, err := s.flags.CheckRestore(ctx, command)
		if err != nil {
			return err
		}
		segments, err := s.flags.SegmentVersions(ctx, command.ProjectId, checked.SegmentKeys)
		if err != nil {
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagRestore,
			TargetName:    checked.Key,
			Change:        domain.ChangeRequestChange{FlagId: command.FlagId, Version: command.Version, RestoreVersion: command.RestoreVersion, Segments: segments},
			CreatedBy:     command.UserId,
		})
		return err
	})
	if err != nil {
		return domain.Flag{}, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return domain.Flag{}, request, nil
	}
	slog.InfoContext(ctx, "Restored flag version", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "restored_version", command.RestoreVersion, "version", flag.Version)
	return flag, nil, nil
}

func (s *FlagApplicationService) applyRestore(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, error) {
	flag, err := s.flags.Restore(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	return flag, s.audit.RecordFlagEvent(ctx, command.ProjectId, domain.AuditFlagRestored, flag, command.UserId)
}

func (s *FlagApplicationService) PatchFlag(ctx context.Context, command domain.PatchFlagCommand) (domain.Flag, *domain.ChangeRequestWithActors, error) {
	var flag domain.Flag
	var request *domain.ChangeRequestWithActors
	unchanged := false
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		stored, patch, err := s.flags.CheckPatch(ctx, command)
		if err != nil {
			return err
		}
		if patch.Enabled == nil && patch.Tags == nil && patch.Temporary == nil {
			flag, unchanged = stored, true
			return nil
		}
		command.Patch = patch
		if !protected {
			flag, err = s.applyPatch(ctx, command)
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagPatch,
			TargetName:    stored.Key,
			Change: domain.ChangeRequestChange{
				FlagId:    command.FlagId,
				Version:   stored.Version,
				Enabled:   command.Patch.Enabled,
				Tags:      command.Patch.Tags,
				Temporary: command.Patch.Temporary,
				Before:    patchBefore(stored, command.Patch),
			},
			CreatedBy: command.UserId,
		})
		return err
	})
	if err != nil {
		return domain.Flag{}, nil, err
	}
	if unchanged {
		return flag, nil, nil
	}
	if request != nil {
		logRaised(ctx, *request)
		return domain.Flag{}, request, nil
	}
	slog.InfoContext(ctx, "Changed flag", "environment_id", flag.EnvironmentId, "flag_id", flag.Id, "enabled", flag.Enabled,
		"temporary", flag.Temporary, "tags", flag.Tags)
	if command.Patch.Enabled != nil {
		s.publish(ctx, command.ProjectKey, command.EnvironmentKey, flag)
	}
	return flag, nil, nil
}

func (s *FlagApplicationService) applyPatch(ctx context.Context, command domain.PatchFlagCommand) (domain.Flag, error) {
	flag, err := s.flags.Patch(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	if command.Patch.Enabled != nil {
		eventType := domain.AuditFlagDisabled
		if *command.Patch.Enabled {
			eventType = domain.AuditFlagEnabled
		}
		if err := s.audit.RecordFlagEvent(ctx, command.ProjectId, eventType, flag, command.UserId); err != nil {
			return domain.Flag{}, err
		}
	}
	if command.Patch.Tags != nil || command.Patch.Temporary != nil {
		return flag, s.audit.RecordFlagEvent(ctx, command.ProjectId, domain.AuditFlagUpdated, flag, command.UserId)
	}
	return flag, nil
}

func (s *FlagApplicationService) ArchiveFlags(ctx context.Context, command domain.ArchiveFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error) {
	var archived []domain.Flag
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			archived, err = s.applyArchive(ctx, command)
			return err
		}
		flags, err := s.flags.CheckArchive(ctx, command)
		if err != nil {
			return err
		}
		changes := changeRequestFlags(flags)
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagArchive,
			TargetName:    changeRequestFlagsTargetName(changes),
			Change:        domain.ChangeRequestChange{Flags: changes},
			CreatedBy:     command.UserId,
		})
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return nil, request, nil
	}
	slog.InfoContext(ctx, "Archived flags", "environment_id", command.EnvironmentId, "flag_ids", command.FlagIds)
	return archived, nil, nil
}

func (s *FlagApplicationService) applyArchive(ctx context.Context, command domain.ArchiveFlagsCommand) ([]domain.Flag, error) {
	flags, err := s.flags.Archive(ctx, command)
	if err != nil {
		return nil, err
	}
	return flags, s.audit.RecordFlagEvents(ctx, command.ProjectId, domain.AuditFlagArchived, flags, command.UserId)
}

func (s *FlagApplicationService) UnarchiveFlags(ctx context.Context, command domain.UnarchiveFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error) {
	var unarchived []domain.Flag
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			unarchived, err = s.applyUnarchive(ctx, command)
			return err
		}
		flags, err := s.flags.CheckUnarchive(ctx, command)
		if err != nil {
			return err
		}
		changes := changeRequestFlags(flags)
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagUnarchive,
			TargetName:    changeRequestFlagsTargetName(changes),
			Change:        domain.ChangeRequestChange{Flags: changes},
			CreatedBy:     command.UserId,
		})
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return nil, request, nil
	}
	slog.InfoContext(ctx, "Unarchived flags", "environment_id", command.EnvironmentId, "flag_ids", command.FlagIds)
	return unarchived, nil, nil
}

func (s *FlagApplicationService) applyUnarchive(ctx context.Context, command domain.UnarchiveFlagsCommand) ([]domain.Flag, error) {
	flags, err := s.flags.Unarchive(ctx, command)
	if err != nil {
		return nil, err
	}
	return flags, s.audit.RecordFlagEvents(ctx, command.ProjectId, domain.AuditFlagUnarchived, flags, command.UserId)
}

func (s *FlagApplicationService) CompareFlags(ctx context.Context, query domain.CompareFlagsQuery) (domain.Page[domain.FlagComparison], error) {
	return s.flags.Compare(ctx, query)
}

func (s *FlagApplicationService) PromoteFlags(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, *domain.ChangeRequestWithActors, error) {
	var flags []domain.Flag
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.Access.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.Access.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			flags, err = s.applyPromote(ctx, command)
			return err
		}
		promoted, err := s.flags.CheckPromote(ctx, command)
		if err != nil {
			return err
		}
		promotions := make([]domain.ChangeRequestFlag, 0, len(command.Flags))
		var segmentKeys []string
		for i, promotion := range command.Flags {
			promotions = append(promotions, domain.ChangeRequestFlag{
				Key:           promotion.Key,
				Version:       promotion.Version,
				TargetVersion: promotion.TargetVersion,
				Tags:          promoted[i].Tags,
				Temporary:     promoted[i].Temporary,
			})
			segmentKeys = append(segmentKeys, promoted[i].SegmentKeys...)
		}
		segments, err := s.flags.SegmentVersions(ctx, command.Access.ProjectId, segmentKeys)
		if err != nil {
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.Access.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagPromote,
			TargetName:    changeRequestFlagsTargetName(promotions),
			Change:        domain.ChangeRequestChange{SourceEnvironmentId: command.SourceEnvironmentId, Flags: promotions, Segments: segments},
			CreatedBy:     command.UserId,
		})
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return nil, request, nil
	}
	flagIds := make([]uint64, 0, len(flags))
	for _, flag := range flags {
		flagIds = append(flagIds, flag.Id)
	}
	slog.InfoContext(ctx, "Promoted flags", "source_environment_id", command.SourceEnvironmentId, "environment_id", command.EnvironmentId, "flag_ids", flagIds)
	return flags, nil, nil
}

func (s *FlagApplicationService) applyPromote(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, error) {
	flags, err := s.flags.Promote(ctx, command)
	if err != nil {
		return nil, err
	}
	return flags, s.audit.RecordFlagEvents(ctx, command.Access.ProjectId, domain.AuditFlagPromoted, flags, command.UserId)
}

func (s *FlagApplicationService) DeleteFlag(ctx context.Context, command domain.DeleteFlagCommand) (*domain.ChangeRequestWithActors, error) {
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		protected, err := s.flags.Protected(ctx, command.ProjectId, command.EnvironmentId)
		if err != nil {
			return err
		}
		if !protected {
			return s.applyDelete(ctx, command)
		}
		stored, err := s.flags.CheckDelete(ctx, command)
		if err != nil {
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:     command.ProjectId,
			EnvironmentId: &command.EnvironmentId,
			Type:          domain.ChangeRequestFlagDelete,
			TargetName:    stored.Key,
			Change:        domain.ChangeRequestChange{FlagId: command.FlagId, Key: stored.Key, Version: stored.Version},
			CreatedBy:     command.UserId,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return request, nil
	}
	slog.InfoContext(ctx, "Deleted flag", "environment_id", command.EnvironmentId, "flag_id", command.FlagId)
	return nil, nil
}

func (s *FlagApplicationService) applyDelete(ctx context.Context, command domain.DeleteFlagCommand) error {
	flag, err := s.flags.Delete(ctx, command)
	if err != nil {
		return err
	}
	return s.audit.RecordFlagEvent(ctx, command.ProjectId, domain.AuditFlagDeleted, flag, command.UserId)
}

func (s *FlagApplicationService) applyChange(ctx context.Context, request domain.ChangeRequest, access domain.Access) error {
	change := request.Change
	environmentId := *request.EnvironmentId
	expected := []domain.ChangeRequestFlag{{Id: change.FlagId, Key: request.TargetName, Version: change.Version}}
	if err := s.flags.CheckSegmentsUnchanged(ctx, request.ProjectId, change.Segments); err != nil {
		return err
	}
	switch request.Type {
	case domain.ChangeRequestFlagCreate:
		_, err := s.applyCreate(ctx, domain.CreateFlagCommand{
			UserId:        request.CreatedBy,
			ProjectId:     request.ProjectId,
			EnvironmentId: environmentId,
			Key:           change.Key,
			Name:          change.Name,
			Description:   change.Description,
			Type:          change.Type,
			Enabled:       change.Enabled != nil && *change.Enabled,
			Tags:          change.Tags,
			Temporary:     change.Temporary,
			Rules:         change.Rules,
			Rollout:       s.flags.ApprovedRollout(change.Rollout, nil),
			StartsAt:      change.StartsAt,
			EndsAt:        change.EndsAt,
		})
		return err
	case domain.ChangeRequestFlagUpdate:
		stored, err := s.flags.CheckUnchanged(ctx, environmentId, expected, nil)
		if err != nil {
			return err
		}
		_, err = s.applyUpdate(ctx, domain.UpdateFlagCommand{
			UserId:        request.CreatedBy,
			ProjectId:     request.ProjectId,
			EnvironmentId: environmentId,
			FlagId:        change.FlagId,
			Version:       change.Version,
			Name:          change.Name,
			Description:   change.Description,
			Rules:         change.Rules,
			Rollout:       s.flags.ApprovedRollout(change.Rollout, stored[0].Rollout),
			StartsAt:      *change.StartsAt,
			EndsAt:        change.EndsAt,
		})
		return err
	case domain.ChangeRequestFlagPatch:
		if _, err := s.flags.CheckUnchanged(ctx, environmentId, expected, change.Before); err != nil {
			return err
		}
		_, err := s.applyPatch(ctx, domain.PatchFlagCommand{
			UserId:        request.CreatedBy,
			ProjectId:     request.ProjectId,
			EnvironmentId: environmentId,
			FlagId:        change.FlagId,
			Patch:         domain.FlagPatch{Enabled: change.Enabled, Tags: change.Tags, Temporary: change.Temporary},
		})
		return err
	case domain.ChangeRequestFlagRestore:
		if _, err := s.flags.CheckUnchanged(ctx, environmentId, expected, nil); err != nil {
			return err
		}
		_, err := s.applyRestore(ctx, domain.RestoreFlagVersionCommand{
			UserId:         request.CreatedBy,
			ProjectId:      request.ProjectId,
			EnvironmentId:  environmentId,
			FlagId:         change.FlagId,
			Version:        change.Version,
			RestoreVersion: change.RestoreVersion,
		})
		return err
	case domain.ChangeRequestFlagArchive:
		if _, err := s.flags.CheckUnchanged(ctx, environmentId, change.Flags, nil); err != nil {
			return err
		}
		_, err := s.applyArchive(ctx, domain.ArchiveFlagsCommand{UserId: request.CreatedBy, ProjectId: request.ProjectId, EnvironmentId: environmentId, FlagIds: changeRequestFlagIds(change.Flags)})
		return err
	case domain.ChangeRequestFlagUnarchive:
		if _, err := s.flags.CheckUnchanged(ctx, environmentId, change.Flags, nil); err != nil {
			return err
		}
		_, err := s.applyUnarchive(ctx, domain.UnarchiveFlagsCommand{UserId: request.CreatedBy, ProjectId: request.ProjectId, EnvironmentId: environmentId, FlagIds: changeRequestFlagIds(change.Flags)})
		return err
	case domain.ChangeRequestFlagPromote:
		if err := s.flags.CheckSourcesUnchanged(ctx, change.SourceEnvironmentId, change.Flags); err != nil {
			return err
		}
		promotions := make([]domain.FlagPromotion, 0, len(change.Flags))
		for _, flag := range change.Flags {
			promotions = append(promotions, domain.FlagPromotion{Key: flag.Key, Version: flag.Version, TargetVersion: flag.TargetVersion})
		}
		_, err := s.applyPromote(ctx, domain.PromoteFlagsCommand{
			UserId:              request.CreatedBy,
			Access:              domain.Access{ProjectId: access.ProjectId, ProjectKey: access.ProjectKey, Owner: true},
			EnvironmentId:       environmentId,
			SourceEnvironmentId: change.SourceEnvironmentId,
			Flags:               promotions,
		})
		return err
	case domain.ChangeRequestFlagDelete:
		if _, err := s.flags.CheckUnchanged(ctx, environmentId, expected, nil); err != nil {
			return err
		}
		return s.applyDelete(ctx, domain.DeleteFlagCommand{UserId: request.CreatedBy, ProjectId: request.ProjectId, EnvironmentId: environmentId, FlagId: change.FlagId})
	}
	return fmt.Errorf("unknown change request type %q", request.Type)
}

func patchBefore(flag domain.Flag, patch domain.FlagPatch) *domain.FlagPatch {
	var before domain.FlagPatch
	if patch.Enabled != nil {
		before.Enabled = &flag.Enabled
	}
	if patch.Tags != nil {
		before.Tags = flag.Tags
	}
	if patch.Temporary != nil {
		before.Temporary = &flag.Temporary
	}
	return &before
}

func changeRequestFlags(flags []domain.Flag) []domain.ChangeRequestFlag {
	changes := make([]domain.ChangeRequestFlag, 0, len(flags))
	for _, flag := range flags {
		changes = append(changes, domain.ChangeRequestFlag{Id: flag.Id, Key: flag.Key, Version: flag.Version})
	}
	return changes
}

func changeRequestFlagIds(flags []domain.ChangeRequestFlag) []uint64 {
	ids := make([]uint64, 0, len(flags))
	for _, flag := range flags {
		ids = append(ids, flag.Id)
	}
	return ids
}

func changeRequestFlagsTargetName(flags []domain.ChangeRequestFlag) string {
	if len(flags) == 1 {
		return flags[0].Key
	}
	return fmt.Sprintf("%d flags", len(flags))
}
