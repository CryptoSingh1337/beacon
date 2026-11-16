package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	maxFlagRules      = 50
	maxFlagRulesBytes = 64 * 1024
	maxRuleValueBytes = 32 * 1024
	maxFlagTags       = 20
	maxArchivedFlags  = 100
	maxPromotedFlags  = 100
)

var flagTypes = []domain.FlagType{domain.BOOLEAN, domain.STRING, domain.NUMBER, domain.JSON}

type FlagDomainService struct {
	flags        port.FlagRepository
	versions     port.FlagVersionRepository
	environments port.EnvironmentRepository
	attributes   port.ContextAttributeRepository
	segments     port.SegmentRepository
	engine       port.EvaluationEngine
	now          func() time.Time
}

func NewFlagDomainService(flags port.FlagRepository, versions port.FlagVersionRepository, environments port.EnvironmentRepository, attributes port.ContextAttributeRepository, segments port.SegmentRepository, engine port.EvaluationEngine) *FlagDomainService {
	return &FlagDomainService{flags: flags, versions: versions, environments: environments, attributes: attributes, segments: segments, engine: engine, now: time.Now}
}

func (s *FlagDomainService) Protected(ctx context.Context, projectId uint64, environmentId uint64) (bool, error) {
	environment, err := s.environments.FindById(ctx, projectId, environmentId)
	return environment.Protected, err
}

func (s *FlagDomainService) Create(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	flag, err := s.checkCreate(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	return s.create(ctx, flag)
}

func (s *FlagDomainService) CheckCreate(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	flag, err := s.checkCreate(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	existing, err := s.flags.FindByKeys(ctx, command.EnvironmentId, []string{command.Key})
	if err != nil {
		return domain.Flag{}, err
	}
	if len(existing) > 0 {
		return domain.Flag{}, domain.ErrFlagKeyTaken
	}
	return flag, nil
}

func (s *FlagDomainService) checkCreate(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	if err := validateKey(command.Key); err != nil {
		return domain.Flag{}, err
	}
	if !slices.Contains(flagTypes, command.Type) {
		return domain.Flag{}, fmt.Errorf("%w: type must be BOOLEAN, STRING, NUMBER or JSON", domain.ErrInvalidInput)
	}
	tags, err := validateTags(command.Tags)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Flag{}, err
	}
	now := s.now()
	startsAt := now
	if command.StartsAt != nil {
		startsAt = *command.StartsAt
	}
	temporary := true
	if command.Temporary != nil {
		temporary = *command.Temporary
	}
	flag, err := s.validate(ctx, domain.Flag{
		EnvironmentId: command.EnvironmentId,
		Key:           command.Key,
		Name:          command.Name,
		Description:   command.Description,
		Type:          command.Type,
		Enabled:       command.Enabled,
		Tags:          tags,
		Temporary:     temporary,
		Rules:         command.Rules,
		Rollout:       command.Rollout,
		StartsAt:      startsAt,
		EndsAt:        command.EndsAt,
		Version:       1,
		CreatedBy:     command.UserId,
		CreatedAt:     now,
	}, nil)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := validateFlagRollout(ctx, s.attributes, command.ProjectId, flag.Rollout, nil); err != nil {
		return domain.Flag{}, err
	}
	if err := s.checkSegments(ctx, command.ProjectId, flag.Rules); err != nil {
		return domain.Flag{}, err
	}
	return flag, nil
}

func (s *FlagDomainService) List(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.FlagSummary], error) {
	filter := query.Filter
	filter.Search = strings.TrimSpace(filter.Search)
	return s.flags.FindByEnvironment(ctx, query.EnvironmentId, filter, query.Page)
}

func (s *FlagDomainService) ListActive(ctx context.Context, environmentId uint64) ([]domain.Flag, error) {
	return s.flags.FindActiveByEnvironment(ctx, environmentId)
}

func (s *FlagDomainService) ListTags(ctx context.Context, query domain.ListFlagTagsQuery) ([]string, error) {
	return s.flags.FindTags(ctx, query.EnvironmentId)
}

func (s *FlagDomainService) Get(ctx context.Context, query domain.GetFlagQuery) (domain.Flag, error) {
	return s.flags.FindById(ctx, query.EnvironmentId, query.FlagId)
}

func (s *FlagDomainService) Test(ctx context.Context, query domain.TestFlagQuery) (domain.FlagTest, error) {
	flag, err := s.flags.FindById(ctx, query.EnvironmentId, query.FlagId)
	if err != nil {
		return domain.FlagTest{}, err
	}
	keys, _, err := segmentKeys(ctx, s.engine, flag.Rules)
	if err != nil {
		return domain.FlagTest{}, err
	}
	var segments []domain.Segment
	if len(keys) > 0 {
		if segments, err = s.segments.FindByKeys(ctx, query.ProjectId, keys); err != nil {
			return domain.FlagTest{}, err
		}
	}
	now := s.now()
	input := domain.EvaluationInput{Rules: flag.Rules, Segments: segments, Data: query.Data}
	if flag.Rollout != nil {
		input.Rollout = &domain.RolloutInput{Seed: flag.Key, Attribute: flag.Rollout.Config.Attribute, Percentage: rolloutPercentage(*flag.Rollout, now)}
	}
	evaluation := s.engine.Evaluate(ctx, input)
	test := domain.FlagTest{RuleId: evaluation.RuleId, Rules: evaluation.Rules}
	if input.Rollout != nil {
		test.Rollout = &domain.FlagRolloutTest{Percentage: input.Rollout.Percentage, Evaluation: *evaluation.Rollout}
	}
	switch {
	case !flag.Enabled:
		test.Reason = domain.FlagTestDisabled
	case now.Before(flag.StartsAt):
		test.Reason = domain.FlagTestNotStarted
	case flag.EndsAt != nil && !now.Before(*flag.EndsAt):
		test.Reason = domain.FlagTestEnded
	case test.Rollout != nil && !test.Rollout.Evaluation.Included:
		test.Reason = domain.FlagTestNotInRollout
	case evaluation.RuleId == "":
		test.Reason = domain.FlagTestNoMatch
	default:
		test.Reason = domain.FlagTestMatched
		for _, rule := range flag.Rules {
			if rule.Id == evaluation.RuleId {
				test.Value = &rule.Value
				break
			}
		}
	}
	return test, nil
}

func (s *FlagDomainService) Update(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	flag, err := s.CheckUpdate(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	return s.update(ctx, flag)
}

func (s *FlagDomainService) CheckUpdate(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	stored, err := s.flags.FindById(ctx, command.EnvironmentId, command.FlagId)
	if err != nil {
		return domain.Flag{}, err
	}
	if stored.ArchivedAt != nil {
		return domain.Flag{}, domain.ErrFlagArchived
	}
	if stored.Version != command.Version {
		return domain.Flag{}, domain.ErrFlagChanged
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Flag{}, err
	}
	flag, err := s.validate(ctx, domain.Flag{
		Id:            command.FlagId,
		EnvironmentId: command.EnvironmentId,
		Key:           stored.Key,
		Name:          command.Name,
		Description:   command.Description,
		Type:          stored.Type,
		Rules:         command.Rules,
		Rollout:       command.Rollout,
		StartsAt:      command.StartsAt,
		EndsAt:        command.EndsAt,
		Version:       command.Version,
		UpdatedBy:     &command.UserId,
	}, stored.Rules)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := validateFlagRollout(ctx, s.attributes, command.ProjectId, flag.Rollout, stored.Rollout); err != nil {
		return domain.Flag{}, err
	}
	if err := s.checkSegments(ctx, command.ProjectId, flag.Rules); err != nil {
		return domain.Flag{}, err
	}
	return flag, nil
}

func (s *FlagDomainService) ListVersions(ctx context.Context, query domain.ListFlagVersionsQuery) (domain.Page[domain.FlagVersionWithAuthor], error) {
	if _, err := s.flags.FindById(ctx, query.EnvironmentId, query.FlagId); err != nil {
		return domain.Page[domain.FlagVersionWithAuthor]{}, err
	}
	return s.versions.FindByFlag(ctx, query.FlagId, query.Page)
}

func (s *FlagDomainService) Restore(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, error) {
	flag, err := s.CheckRestore(ctx, command)
	if err != nil {
		return domain.Flag{}, err
	}
	return s.update(ctx, flag)
}

func (s *FlagDomainService) CheckRestore(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, error) {
	stored, err := s.flags.FindById(ctx, command.EnvironmentId, command.FlagId)
	if err != nil {
		return domain.Flag{}, err
	}
	if stored.ArchivedAt != nil {
		return domain.Flag{}, domain.ErrFlagArchived
	}
	if stored.Version != command.Version {
		return domain.Flag{}, domain.ErrFlagChanged
	}
	if command.RestoreVersion > stored.Version {
		return domain.Flag{}, domain.ErrNotFound
	}
	version, err := s.versions.FindByVersion(ctx, command.FlagId, command.RestoreVersion)
	if err != nil {
		return domain.Flag{}, err
	}
	snapshot := version.Snapshot
	if snapshot.Schema != domain.FlagSnapshotSchema {
		return domain.Flag{}, fmt.Errorf("unsupported flag snapshot schema %q", snapshot.Schema)
	}
	flag, err := s.validate(ctx, domain.Flag{
		Id:            command.FlagId,
		EnvironmentId: command.EnvironmentId,
		Key:           stored.Key,
		Name:          snapshot.Name,
		Description:   snapshot.Description,
		Type:          stored.Type,
		Rules:         snapshot.Rules,
		Rollout:       snapshot.Rollout,
		StartsAt:      snapshot.StartsAt,
		EndsAt:        snapshot.EndsAt,
		Version:       command.Version,
		UpdatedBy:     &command.UserId,
	}, snapshot.Rules)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := validateFlagRollout(ctx, s.attributes, command.ProjectId, flag.Rollout, stored.Rollout); err != nil {
		return domain.Flag{}, err
	}
	if err := s.checkSegments(ctx, command.ProjectId, flag.Rules); err != nil {
		return domain.Flag{}, err
	}
	return flag, nil
}

func (s *FlagDomainService) create(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	created, err := s.flags.Create(ctx, flag)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := s.versions.Create(ctx, []domain.FlagVersion{flagVersion(created)}); err != nil {
		return domain.Flag{}, err
	}
	return created, nil
}

func (s *FlagDomainService) update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	updated, err := s.flags.Update(ctx, flag)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Flag{}, domain.ErrFlagChanged
	}
	if err != nil {
		return domain.Flag{}, err
	}
	if err := s.versions.Create(ctx, []domain.FlagVersion{flagVersion(updated)}); err != nil {
		return domain.Flag{}, err
	}
	return updated, nil
}

func flagVersion(flag domain.Flag) domain.FlagVersion {
	createdBy, createdAt := flag.CreatedBy, flag.CreatedAt
	if flag.UpdatedBy != nil {
		createdBy = *flag.UpdatedBy
	}
	if flag.UpdatedAt != nil {
		createdAt = *flag.UpdatedAt
	}
	return domain.FlagVersion{
		FlagId:  flag.Id,
		Version: flag.Version,
		Snapshot: domain.FlagSnapshot{
			Schema:      domain.FlagSnapshotSchema,
			Name:        flag.Name,
			Description: flag.Description,
			Rules:       flag.Rules,
			Rollout:     flag.Rollout,
			StartsAt:    flag.StartsAt,
			EndsAt:      flag.EndsAt,
		},
		CreatedBy: createdBy,
		CreatedAt: createdAt,
	}
}

func (s *FlagDomainService) CheckPatch(ctx context.Context, command domain.PatchFlagCommand) (domain.Flag, domain.FlagPatch, error) {
	patch := command.Patch
	if patch.Tags != nil {
		tags, err := validateTags(patch.Tags)
		if err != nil {
			return domain.Flag{}, domain.FlagPatch{}, err
		}
		patch.Tags = tags
	}
	stored, err := s.flags.FindById(ctx, command.EnvironmentId, command.FlagId)
	if err != nil {
		return domain.Flag{}, domain.FlagPatch{}, err
	}
	if stored.ArchivedAt != nil {
		return domain.Flag{}, domain.FlagPatch{}, domain.ErrFlagArchived
	}
	if patch.Enabled != nil && *patch.Enabled == stored.Enabled {
		patch.Enabled = nil
	}
	if patch.Tags != nil && slices.Equal(patch.Tags, stored.Tags) {
		patch.Tags = nil
	}
	if patch.Temporary != nil && *patch.Temporary == stored.Temporary {
		patch.Temporary = nil
	}
	return stored, patch, nil
}

func (s *FlagDomainService) CheckUnchanged(ctx context.Context, environmentId uint64, expected []domain.ChangeRequestFlag, before *domain.FlagPatch) ([]domain.Flag, error) {
	ids := make([]uint64, 0, len(expected))
	for _, flag := range expected {
		ids = append(ids, flag.Id)
	}
	flags, err := s.flags.FindByIds(ctx, environmentId, ids)
	if err != nil {
		return nil, err
	}
	for _, flag := range expected {
		index := slices.IndexFunc(flags, func(stored domain.Flag) bool { return stored.Id == flag.Id })
		if index < 0 || flags[index].Version != flag.Version || (before != nil && patchedSince(flags[index], *before)) {
			return nil, fmt.Errorf("%s: %w", flag.Key, domain.ErrFlagChanged)
		}
	}
	return flags, nil
}

func patchedSince(flag domain.Flag, before domain.FlagPatch) bool {
	return (before.Enabled != nil && *before.Enabled != flag.Enabled) ||
		(before.Temporary != nil && *before.Temporary != flag.Temporary) ||
		(before.Tags != nil && !slices.Equal(before.Tags, flag.Tags))
}

func (s *FlagDomainService) ApprovedRollout(rollout *domain.FlagRollout, stored *domain.FlagRollout) *domain.FlagRollout {
	return approvedRollout(rollout, stored, s.now())
}

func (s *FlagDomainService) Patch(ctx context.Context, command domain.PatchFlagCommand) (domain.Flag, error) {
	patch := command.Patch
	if patch.Tags != nil {
		tags, err := validateTags(patch.Tags)
		if err != nil {
			return domain.Flag{}, err
		}
		patch.Tags = tags
	}
	flag, err := s.flags.Patch(ctx, command.EnvironmentId, command.FlagId, patch, command.UserId)
	if !errors.Is(err, domain.ErrNotFound) {
		return flag, err
	}
	if _, err := s.flags.FindById(ctx, command.EnvironmentId, command.FlagId); err != nil {
		return domain.Flag{}, err
	}
	return domain.Flag{}, domain.ErrFlagArchived
}

func (s *FlagDomainService) Archive(ctx context.Context, command domain.ArchiveFlagsCommand) ([]domain.Flag, error) {
	if _, err := s.CheckArchive(ctx, command); err != nil {
		return nil, err
	}
	return s.flags.Archive(ctx, command.EnvironmentId, command.FlagIds, command.UserId)
}

func (s *FlagDomainService) CheckArchive(ctx context.Context, command domain.ArchiveFlagsCommand) ([]domain.Flag, error) {
	flags, err := s.find(ctx, command.EnvironmentId, command.FlagIds)
	if err != nil {
		return nil, err
	}
	for _, flag := range flags {
		if flag.Enabled {
			return nil, fmt.Errorf("flag %s is on: %w", flag.Key, domain.ErrFlagEnabled)
		}
	}
	return flags, nil
}

func (s *FlagDomainService) CheckUnarchive(ctx context.Context, command domain.UnarchiveFlagsCommand) ([]domain.Flag, error) {
	return s.find(ctx, command.EnvironmentId, command.FlagIds)
}

func (s *FlagDomainService) Unarchive(ctx context.Context, command domain.UnarchiveFlagsCommand) ([]domain.Flag, error) {
	if _, err := s.CheckUnarchive(ctx, command); err != nil {
		return nil, err
	}
	return s.flags.Unarchive(ctx, command.EnvironmentId, command.FlagIds, command.UserId)
}

func (s *FlagDomainService) find(ctx context.Context, environmentId uint64, ids []uint64) ([]domain.Flag, error) {
	if len(ids) > maxArchivedFlags {
		return nil, fmt.Errorf("%w: flag_ids holds at most %d ids", domain.ErrInvalidInput, maxArchivedFlags)
	}
	if err := checkIds(ids, "flag"); err != nil {
		return nil, err
	}
	flags, err := s.flags.FindByIds(ctx, environmentId, ids)
	if err != nil {
		return nil, err
	}
	found := make([]uint64, 0, len(flags))
	for _, flag := range flags {
		found = append(found, flag.Id)
	}
	if err := checkFound(ids, found, "flag"); err != nil {
		return nil, err
	}
	return flags, nil
}

func (s *FlagDomainService) Compare(ctx context.Context, query domain.CompareFlagsQuery) (domain.Page[domain.FlagComparison], error) {
	if _, err := s.promotionTarget(ctx, query.Access, query.SourceEnvironmentId, query.EnvironmentId); err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	sources, err := s.flags.FindComparison(ctx, query.SourceEnvironmentId, query.EnvironmentId, query.Differs, s.now(), query.Page)
	if err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	keys := make([]string, 0, len(sources.Items))
	for _, source := range sources.Items {
		keys = append(keys, source.Key)
	}
	targets, err := s.flags.FindByKeys(ctx, query.EnvironmentId, keys)
	if err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	targetByKey := flagsByKey(targets)
	page := domain.Page[domain.FlagComparison]{Items: make([]domain.FlagComparison, 0, len(sources.Items)), NextCursor: sources.NextCursor}
	for _, source := range sources.Items {
		comparison := domain.FlagComparison{Source: source}
		if target, ok := targetByKey[source.Key]; ok {
			comparison.Target = &target
		}
		page.Items = append(page.Items, comparison)
	}
	return page, nil
}

func (s *FlagDomainService) Promote(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, error) {
	promoted, err := s.checkPromote(ctx, command)
	if err != nil {
		return nil, err
	}
	var creates, updates []domain.Flag
	for _, flag := range promoted {
		if flag.Id == 0 {
			creates = append(creates, flag)
		} else {
			updates = append(updates, flag)
		}
	}
	created, err := s.flags.CreateMany(ctx, creates)
	if err != nil {
		return nil, err
	}
	updated, err := s.flags.UpdatePromoted(ctx, updates)
	if err != nil {
		return nil, err
	}
	saved := flagsByKey(append(created, updated...))
	written := make([]domain.Flag, 0, len(promoted))
	versions := make([]domain.FlagVersion, 0, len(promoted))
	for _, flag := range promoted {
		stored, ok := saved[flag.Key]
		if !ok {
			return nil, fmt.Errorf("%s: %w", flag.Key, domain.ErrFlagChanged)
		}
		written = append(written, stored)
		versions = append(versions, flagVersion(stored))
	}
	if err := s.versions.Create(ctx, versions); err != nil {
		return nil, err
	}
	return written, nil
}

func (s *FlagDomainService) CheckPromote(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, error) {
	return s.checkPromote(ctx, command)
}

func (s *FlagDomainService) CheckSourcesUnchanged(ctx context.Context, sourceEnvironmentId uint64, expected []domain.ChangeRequestFlag) error {
	keys := make([]string, 0, len(expected))
	for _, flag := range expected {
		keys = append(keys, flag.Key)
	}
	sources, err := s.flags.FindByKeys(ctx, sourceEnvironmentId, keys)
	if err != nil {
		return err
	}
	sourceByKey := flagsByKey(sources)
	for _, flag := range expected {
		source, ok := sourceByKey[flag.Key]
		if !ok || source.Version != flag.Version || source.Temporary != flag.Temporary || !slices.Equal(source.Tags, flag.Tags) {
			return fmt.Errorf("%s: %w", flag.Key, domain.ErrFlagChanged)
		}
	}
	return nil
}

func (s *FlagDomainService) checkPromote(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, error) {
	if len(command.Flags) > maxPromotedFlags {
		return nil, fmt.Errorf("%w: flags holds at most %d flags", domain.ErrInvalidInput, maxPromotedFlags)
	}
	keys := make([]string, 0, len(command.Flags))
	creates := false
	for _, promotion := range command.Flags {
		keys = append(keys, promotion.Key)
		creates = creates || promotion.TargetVersion == nil
	}
	if err := checkIds(keys, "flag"); err != nil {
		return nil, err
	}
	target, err := s.promotionTarget(ctx, command.Access, command.SourceEnvironmentId, command.EnvironmentId)
	if err != nil {
		return nil, err
	}
	if creates {
		if err := decide(command.Access, domain.FlagCreate, domain.EnvironmentResource(command.Access.ProjectKey, target.Key)); err != nil {
			return nil, err
		}
	}
	sources, err := s.flags.FindByKeys(ctx, command.SourceEnvironmentId, keys)
	if err != nil {
		return nil, err
	}
	targets, err := s.flags.FindByKeys(ctx, command.EnvironmentId, keys)
	if err != nil {
		return nil, err
	}
	sourceByKey, targetByKey := flagsByKey(sources), flagsByKey(targets)
	if err := checkFound(keys, slices.Collect(maps.Keys(sourceByKey)), "flag"); err != nil {
		return nil, err
	}
	attributes := loadedAttributes{}
	if slices.ContainsFunc(sources, func(source domain.Flag) bool { return source.Rollout != nil }) {
		declared, err := s.attributes.FindByProject(ctx, command.Access.ProjectId)
		if err != nil {
			return nil, err
		}
		for _, attribute := range declared {
			attributes[attribute.Path] = attribute
		}
	}
	now := s.now()
	promoted := make([]domain.Flag, 0, len(command.Flags))
	for _, promotion := range command.Flags {
		from := sourceByKey[promotion.Key]
		to, exists := targetByKey[promotion.Key]
		if err := checkPromotion(promotion, from, to, exists); err != nil {
			return nil, fmt.Errorf("%s: %w", promotion.Key, err)
		}
		flag := domain.Flag{
			Id:            to.Id,
			EnvironmentId: command.EnvironmentId,
			Key:           from.Key,
			Name:          from.Name,
			Description:   from.Description,
			Type:          from.Type,
			Enabled:       to.Enabled,
			Tags:          from.Tags,
			Temporary:     from.Temporary,
			Rules:         from.Rules,
			Rollout:       promotedRollout(from.Rollout, to.Rollout, now),
			StartsAt:      promotedStart(from, to, exists, now),
			EndsAt:        from.EndsAt,
			Version:       to.Version,
			CreatedBy:     command.UserId,
			CreatedAt:     now,
			UpdatedBy:     &command.UserId,
		}
		if !exists {
			flag.Version = 1
		}
		flag, err = s.validate(ctx, flag, from.Rules)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", promotion.Key, err)
		}
		if err := validateFlagRollout(ctx, attributes, command.Access.ProjectId, flag.Rollout, to.Rollout); err != nil {
			return nil, fmt.Errorf("%s: %w", promotion.Key, err)
		}
		promoted = append(promoted, flag)
	}
	var used []string
	for _, flag := range promoted {
		used = append(used, flag.SegmentKeys...)
	}
	if len(used) == 0 {
		return promoted, nil
	}
	slices.Sort(used)
	segments, err := s.segments.FindByKeys(ctx, command.Access.ProjectId, slices.Compact(used))
	if err != nil {
		return nil, err
	}
	for _, flag := range promoted {
		keys, positions, err := segmentKeys(ctx, s.engine, flag.Rules)
		if err == nil {
			err = unknownSegment(keys, positions, segments)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", flag.Key, err)
		}
	}
	return promoted, nil
}

func (s *FlagDomainService) promotionTarget(ctx context.Context, access domain.Access, sourceId uint64, targetId uint64) (domain.Environment, error) {
	if sourceId == targetId {
		return domain.Environment{}, fmt.Errorf("%w: source_environment_id must be another environment", domain.ErrInvalidInput)
	}
	environments, err := s.environments.FindByProject(ctx, access.ProjectId)
	if err != nil {
		return domain.Environment{}, err
	}
	var source, target *domain.Environment
	for i := range environments {
		switch environments[i].Id {
		case sourceId:
			source = &environments[i]
		case targetId:
			target = &environments[i]
		}
	}
	if source == nil {
		return domain.Environment{}, fmt.Errorf("%w: unknown environment %d", domain.ErrInvalidInput, sourceId)
	}
	if target == nil {
		return domain.Environment{}, domain.ErrNotFound
	}
	if err := decide(access, domain.EnvironmentRead, domain.EnvironmentResource(access.ProjectKey, source.Key)); err != nil {
		return domain.Environment{}, err
	}
	return *target, nil
}

func checkPromotion(promotion domain.FlagPromotion, from domain.Flag, to domain.Flag, exists bool) error {
	switch {
	case from.ArchivedAt != nil:
		return domain.ErrFlagArchived
	case from.Version != promotion.Version:
		return domain.ErrFlagChanged
	case promotion.TargetVersion == nil && exists:
		return domain.ErrFlagKeyTaken
	case promotion.TargetVersion != nil && (!exists || to.Version != *promotion.TargetVersion):
		return domain.ErrFlagChanged
	case exists && to.ArchivedAt != nil:
		return domain.ErrFlagArchived
	case exists && to.Type != from.Type:
		return domain.ErrFlagTypeDiffers
	}
	return nil
}

func promotedRollout(rollout *domain.FlagRollout, stored *domain.FlagRollout, now time.Time) *domain.FlagRollout {
	if rollout == nil || rollout.Type != domain.GRADUAL {
		return rollout
	}
	promoted := *rollout
	promoted.StartsAt = &now
	if stored != nil && stored.Type == rollout.Type && reflect.DeepEqual(stored.Config, rollout.Config) {
		promoted.StartsAt = stored.StartsAt
	}
	return &promoted
}

func promotedStart(from domain.Flag, to domain.Flag, exists bool, now time.Time) time.Time {
	if exists && !from.StartsAt.After(now) && !to.StartsAt.After(now) && (from.EndsAt == nil || from.EndsAt.After(to.StartsAt)) {
		return to.StartsAt
	}
	return from.StartsAt
}

func flagsByKey(flags []domain.Flag) map[string]domain.Flag {
	byKey := make(map[string]domain.Flag, len(flags))
	for _, flag := range flags {
		byKey[flag.Key] = flag
	}
	return byKey
}

func (s *FlagDomainService) Delete(ctx context.Context, command domain.DeleteFlagCommand) (domain.Flag, error) {
	return s.flags.Delete(ctx, command.EnvironmentId, command.FlagId, command.UserId)
}

func (s *FlagDomainService) CheckDelete(ctx context.Context, command domain.DeleteFlagCommand) (domain.Flag, error) {
	return s.flags.FindById(ctx, command.EnvironmentId, command.FlagId)
}

func (s *FlagDomainService) validate(ctx context.Context, flag domain.Flag, stored []domain.FlagRule) (domain.Flag, error) {
	name, err := validateName(flag.Name)
	if err != nil {
		return domain.Flag{}, err
	}
	rules, inspections, err := s.validateRules(ctx, flag.Type, flag.Rules, stored)
	if err != nil {
		return domain.Flag{}, err
	}
	if flag.EndsAt != nil && !flag.EndsAt.After(flag.StartsAt) {
		return domain.Flag{}, fmt.Errorf("%w: ends_at must be after starts_at", domain.ErrInvalidInput)
	}
	flag.Name, flag.Rules = name, rules
	flag.SegmentKeys, flag.AttributePaths = flagReferences(inspections, flag.Rollout)
	return flag, nil
}

func (s *FlagDomainService) validateRules(ctx context.Context, flagType domain.FlagType, rules []domain.FlagRule, stored []domain.FlagRule) ([]domain.FlagRule, []domain.RuleInspection, error) {
	if len(rules) > maxFlagRules {
		return nil, nil, fmt.Errorf("%w: a flag has at most %d rules", domain.ErrInvalidInput, maxFlagRules)
	}
	unused := make(map[string]bool, len(stored))
	for _, rule := range stored {
		unused[rule.Id] = true
	}
	validated := make([]domain.FlagRule, 0, len(rules))
	inspections := make([]domain.RuleInspection, 0, len(rules))
	size := 0
	for i, rule := range rules {
		switch {
		case rule.Id == "":
			rule.Id = newKey()
		case unused[rule.Id]:
			delete(unused, rule.Id)
		default:
			return nil, nil, fmt.Errorf("rule %d: %w: id %q isn't one of the flag's rules", i+1, domain.ErrInvalidInput, rule.Id)
		}
		value, err := validateFlagValue(flagType, rule.Value)
		if err != nil {
			return nil, nil, fmt.Errorf("rule %d: %w", i+1, err)
		}
		var expression *string
		if rule.Expression != nil {
			if trimmed := strings.TrimSpace(*rule.Expression); trimmed != "" {
				inspection, err := s.engine.Inspect(ctx, trimmed)
				if err != nil {
					return nil, nil, fmt.Errorf("rule %d: %w", i+1, err)
				}
				expression = &trimmed
				inspections = append(inspections, inspection)
			}
		}
		if expression == nil && i != len(rules)-1 {
			return nil, nil, fmt.Errorf("rule %d: %w: only the last rule can leave out the expression", i+1, domain.ErrInvalidInput)
		}
		size += len(value)
		if expression != nil {
			size += len(*expression)
		}
		if size > maxFlagRulesBytes {
			return nil, nil, fmt.Errorf("%w: a flag's rule expressions and values are at most %d KiB together", domain.ErrInvalidInput, maxFlagRulesBytes/1024)
		}
		validated = append(validated, domain.FlagRule{Id: rule.Id, Expression: expression, Value: value})
	}
	return validated, inspections, nil
}

func flagReferences(inspections []domain.RuleInspection, rollout *domain.FlagRollout) ([]string, []string) {
	segmentKeys, attributePaths := []string{}, []string{}
	for _, inspection := range inspections {
		segmentKeys = append(segmentKeys, inspection.Segments...)
		for _, attribute := range inspection.Attributes {
			attributePaths = append(attributePaths, attribute.Path)
		}
	}
	if rollout != nil && rollout.Config.Attribute != "" {
		attributePaths = append(attributePaths, rollout.Config.Attribute)
	}
	slices.Sort(segmentKeys)
	slices.Sort(attributePaths)
	return slices.Compact(segmentKeys), slices.Compact(attributePaths)
}

func (s *FlagDomainService) checkSegments(ctx context.Context, projectId uint64, rules []domain.FlagRule) error {
	keys, positions, err := segmentKeys(ctx, s.engine, rules)
	if err != nil || len(keys) == 0 {
		return err
	}
	segments, err := s.segments.FindByKeys(ctx, projectId, keys)
	if err != nil {
		return err
	}
	return unknownSegment(keys, positions, segments)
}

func (s *FlagDomainService) SegmentVersions(ctx context.Context, projectId uint64, keys []string) ([]domain.ChangeRequestSegment, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	segments, err := s.segments.FindByKeys(ctx, projectId, keys)
	if err != nil {
		return nil, err
	}
	versions := make([]domain.ChangeRequestSegment, 0, len(segments))
	for _, segment := range segments {
		versions = append(versions, domain.ChangeRequestSegment{Id: segment.Id, Key: segment.Key, Version: segment.Version})
	}
	return versions, nil
}

func (s *FlagDomainService) CheckSegmentsUnchanged(ctx context.Context, projectId uint64, expected []domain.ChangeRequestSegment) error {
	if len(expected) == 0 {
		return nil
	}
	keys := make([]string, 0, len(expected))
	for _, segment := range expected {
		keys = append(keys, segment.Key)
	}
	segments, err := s.segments.FindByKeys(ctx, projectId, keys)
	if err != nil {
		return err
	}
	for _, segment := range expected {
		if !slices.ContainsFunc(segments, func(stored domain.Segment) bool { return stored.Id == segment.Id && stored.Version == segment.Version }) {
			return fmt.Errorf("%s: %w", segment.Key, domain.ErrSegmentChanged)
		}
	}
	return nil
}

func unknownSegment(keys []string, positions map[string]int, segments []domain.Segment) error {
	for _, key := range keys {
		if !slices.ContainsFunc(segments, func(segment domain.Segment) bool { return segment.Key == key }) {
			return fmt.Errorf("rule %d: %w: unknown segment %q", positions[key], domain.ErrInvalidInput, key)
		}
	}
	return nil
}

func segmentKeys(ctx context.Context, engine port.EvaluationEngine, rules []domain.FlagRule) ([]string, map[string]int, error) {
	var keys []string
	positions := map[string]int{}
	for i, rule := range rules {
		if rule.Expression == nil {
			continue
		}
		inspection, err := engine.Inspect(ctx, *rule.Expression)
		if errors.Is(err, domain.ErrInvalidRule) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		for _, key := range inspection.Segments {
			if _, seen := positions[key]; !seen {
				positions[key] = i + 1
				keys = append(keys, key)
			}
		}
	}
	return keys, positions, nil
}

func validateTags(tags []string) ([]string, error) {
	if len(tags) > maxFlagTags {
		return nil, fmt.Errorf("%w: a flag has at most %d tags", domain.ErrInvalidInput, maxFlagTags)
	}
	sorted := append([]string{}, tags...)
	slices.Sort(sorted)
	for i, tag := range sorted {
		if len(tag) > maxKeyLength || !keyPattern.MatchString(tag) {
			return nil, fmt.Errorf("%w: tag %q must use only a-z, 0-9, _ and - and be at most %d characters", domain.ErrInvalidInput, tag, maxKeyLength)
		}
		if i > 0 && tag == sorted[i-1] {
			return nil, fmt.Errorf("%w: tag %q is repeated", domain.ErrInvalidInput, tag)
		}
	}
	return sorted, nil
}

func validateFlagValue(flagType domain.FlagType, value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("%w: value is required", domain.ErrInvalidInput)
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return "", fmt.Errorf("%w: value must be valid JSON", domain.ErrInvalidInput)
	}
	var valueType domain.FlagType
	switch decoded.(type) {
	case bool:
		valueType = domain.BOOLEAN
	case string:
		valueType = domain.STRING
	case float64:
		valueType = domain.NUMBER
	case map[string]any, []any:
		valueType = domain.JSON
	}
	if valueType != flagType {
		return "", fmt.Errorf("%w: value must match type %s", domain.ErrInvalidInput, flagType)
	}
	if hasUnpairedSurrogate(value) {
		return "", fmt.Errorf("%w: value can't contain an unpaired surrogate escape", domain.ErrInvalidInput)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(value)); err != nil {
		return "", err
	}
	if compact.Len() > maxRuleValueBytes {
		return "", fmt.Errorf("%w: value must be at most %d KiB", domain.ErrInvalidInput, maxRuleValueBytes/1024)
	}
	return compact.String(), nil
}

func hasUnpairedSurrogate(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' {
			continue
		}
		unit, isUnit := escapedUnit(value[i:])
		switch {
		case !isUnit:
			i++
		case !utf16.IsSurrogate(unit):
			i += 5
		default:
			next, _ := escapedUnit(value[i+6:])
			if utf16.DecodeRune(unit, next) == unicode.ReplacementChar {
				return true
			}
			i += 11
		}
	}
	return false
}

func escapedUnit(text string) (rune, bool) {
	if len(text) < 6 || text[0] != '\\' || text[1] != 'u' {
		return 0, false
	}
	unit, err := strconv.ParseUint(text[2:6], 16, 16)
	return rune(unit), err == nil
}
