package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const (
	maxFlagRules     = 50
	maxFlagTags      = 20
	maxArchivedFlags = 100
	maxPromotedFlags = 100
)

var flagTypes = []domain.FlagType{domain.BOOLEAN, domain.STRING, domain.NUMBER, domain.JSON}

type FlagDomainService struct {
	flags        port.FlagRepository
	versions     port.FlagVersionRepository
	environments port.EnvironmentRepository
	attributes   port.ContextAttributeRepository
	engine       port.EvaluationEngine
	now          func() time.Time
}

func NewFlagDomainService(flags port.FlagRepository, versions port.FlagVersionRepository, environments port.EnvironmentRepository, attributes port.ContextAttributeRepository, engine port.EvaluationEngine) *FlagDomainService {
	return &FlagDomainService{flags: flags, versions: versions, environments: environments, attributes: attributes, engine: engine, now: time.Now}
}

func (s *FlagDomainService) Create(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	if len(command.Key) > maxKeyLength || !keyPattern.MatchString(command.Key) {
		return domain.Flag{}, fmt.Errorf("%w: key must use only a-z, 0-9, _ and - and be at most %d characters", domain.ErrInvalidInput, maxKeyLength)
	}
	if !slices.Contains(flagTypes, command.Type) {
		return domain.Flag{}, fmt.Errorf("%w: type must be BOOLEAN, STRING, NUMBER or JSON", domain.ErrInvalidInput)
	}
	tags, err := validateTags(command.Tags)
	if err != nil {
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
	created, err := s.flags.Create(ctx, flag)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := s.saveVersion(ctx, created); err != nil {
		return domain.Flag{}, err
	}
	return created, nil
}

func (s *FlagDomainService) List(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.Flag], error) {
	filter := query.Filter
	filter.Search = strings.TrimSpace(filter.Search)
	return s.flags.FindByEnvironment(ctx, query.EnvironmentId, filter, query.Page)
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
	evaluation := s.engine.EvaluateRules(ctx, flag.Id, flag.Rules, flag.Version, query.Data)
	test := domain.FlagTest{RuleId: evaluation.RuleId, Rules: evaluation.Rules}
	now := s.now()
	if flag.Rollout != nil {
		percentage := rolloutPercentage(*flag.Rollout, now)
		evaluation := s.engine.Rollout(ctx, flag.Key, flag.Rollout.Config.Attribute, percentage, query.Data)
		test.Rollout = &domain.FlagRolloutTest{Percentage: percentage, Evaluation: evaluation}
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
	flag, err := s.validate(ctx, domain.Flag{
		Id:            command.FlagId,
		EnvironmentId: command.EnvironmentId,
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
	return s.update(ctx, flag)
}

func (s *FlagDomainService) ListVersions(ctx context.Context, query domain.ListFlagVersionsQuery) (domain.Page[domain.FlagVersionWithAuthor], error) {
	if _, err := s.flags.FindById(ctx, query.EnvironmentId, query.FlagId); err != nil {
		return domain.Page[domain.FlagVersionWithAuthor]{}, err
	}
	return s.versions.FindByFlag(ctx, query.FlagId, query.Page)
}

func (s *FlagDomainService) Restore(ctx context.Context, command domain.RestoreFlagVersionCommand) (domain.Flag, error) {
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
	return s.update(ctx, flag)
}

func (s *FlagDomainService) update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	updated, err := s.flags.Update(ctx, flag)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Flag{}, domain.ErrFlagChanged
	}
	if err != nil {
		return domain.Flag{}, err
	}
	if err := s.saveVersion(ctx, updated); err != nil {
		return domain.Flag{}, err
	}
	return updated, nil
}

func (s *FlagDomainService) saveVersion(ctx context.Context, flag domain.Flag) error {
	createdBy, createdAt := flag.CreatedBy, flag.CreatedAt
	if flag.UpdatedBy != nil {
		createdBy = *flag.UpdatedBy
	}
	if flag.UpdatedAt != nil {
		createdAt = *flag.UpdatedAt
	}
	return s.versions.Create(ctx, domain.FlagVersion{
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
	})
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

func (s *FlagDomainService) Archive(ctx context.Context, command domain.ArchiveFlagsCommand) error {
	flags, err := s.lock(ctx, command.EnvironmentId, command.FlagIds)
	if err != nil {
		return err
	}
	for _, flag := range flags {
		if flag.Enabled {
			return fmt.Errorf("flag %s is on: %w", flag.Key, domain.ErrFlagEnabled)
		}
	}
	return s.flags.Archive(ctx, command.EnvironmentId, command.FlagIds, command.UserId)
}

func (s *FlagDomainService) Unarchive(ctx context.Context, command domain.UnarchiveFlagsCommand) error {
	if _, err := s.lock(ctx, command.EnvironmentId, command.FlagIds); err != nil {
		return err
	}
	return s.flags.Unarchive(ctx, command.EnvironmentId, command.FlagIds, command.UserId)
}

func (s *FlagDomainService) lock(ctx context.Context, environmentId uint64, ids []uint64) ([]domain.Flag, error) {
	if len(ids) > maxArchivedFlags {
		return nil, fmt.Errorf("%w: flag_ids holds at most %d ids", domain.ErrInvalidInput, maxArchivedFlags)
	}
	if err := checkIds(ids, "flag"); err != nil {
		return nil, err
	}
	flags, err := s.flags.LockByIds(ctx, environmentId, ids)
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
	if _, _, err := s.promotionEnvironments(ctx, query.Access, query.SourceEnvironmentId, query.EnvironmentId); err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	keys, err := s.flags.FindComparison(ctx, query.SourceEnvironmentId, query.EnvironmentId, query.Differs, query.Page)
	if err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	page := domain.Page[domain.FlagComparison]{Items: make([]domain.FlagComparison, 0, len(keys.Items)), NextCursor: keys.NextCursor}
	if len(keys.Items) == 0 {
		return page, nil
	}
	sources, err := s.flags.FindByKeys(ctx, query.SourceEnvironmentId, keys.Items)
	if err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	targets, err := s.flags.FindByKeys(ctx, query.EnvironmentId, keys.Items)
	if err != nil {
		return domain.Page[domain.FlagComparison]{}, err
	}
	sourceByKey, targetByKey := flagsByKey(sources), flagsByKey(targets)
	for _, key := range keys.Items {
		source, ok := sourceByKey[key]
		if !ok {
			continue
		}
		comparison := domain.FlagComparison{Source: source}
		if target, ok := targetByKey[key]; ok {
			comparison.Target = &target
		}
		page.Items = append(page.Items, comparison)
	}
	return page, nil
}

func (s *FlagDomainService) Promote(ctx context.Context, command domain.PromoteFlagsCommand) ([]domain.Flag, error) {
	if len(command.Flags) > maxPromotedFlags {
		return nil, fmt.Errorf("%w: flags holds at most %d flags", domain.ErrInvalidInput, maxPromotedFlags)
	}
	keys := make([]string, 0, len(command.Flags))
	creates := false
	for _, promotion := range command.Flags {
		if slices.Contains(keys, promotion.Key) {
			return nil, fmt.Errorf("%w: flag %s is listed more than once", domain.ErrInvalidInput, promotion.Key)
		}
		keys = append(keys, promotion.Key)
		creates = creates || promotion.TargetVersion == nil
	}
	source, target, err := s.promotionEnvironments(ctx, command.Access, command.SourceEnvironmentId, command.EnvironmentId)
	if err != nil {
		return nil, err
	}
	if creates {
		if err := decide(command.Access, domain.FlagCreate, domain.EnvironmentResource(command.Access.ProjectKey, target.Key)); err != nil {
			return nil, err
		}
	}
	sources, err := s.flags.FindByKeys(ctx, source.Id, keys)
	if err != nil {
		return nil, err
	}
	targets, err := s.flags.FindByKeys(ctx, target.Id, keys)
	if err != nil {
		return nil, err
	}
	sourceByKey, targetByKey := flagsByKey(sources), flagsByKey(targets)
	now := s.now()
	promoted := make([]domain.Flag, 0, len(command.Flags))
	for _, promotion := range command.Flags {
		from, ok := sourceByKey[promotion.Key]
		if !ok {
			return nil, fmt.Errorf("%w: unknown flag %s", domain.ErrInvalidInput, promotion.Key)
		}
		to, exists := targetByKey[promotion.Key]
		var stored *domain.FlagRollout
		if exists {
			stored = to.Rollout
		}
		if err := checkPromotion(promotion, from, to, exists); err != nil {
			return nil, fmt.Errorf("%s: %w", promotion.Key, err)
		}
		tags := from.Tags
		if tags == nil {
			tags = []string{}
		}
		flag := domain.Flag{
			Id:            to.Id,
			EnvironmentId: target.Id,
			Key:           from.Key,
			Name:          from.Name,
			Description:   from.Description,
			Type:          from.Type,
			Enabled:       to.Enabled,
			Tags:          tags,
			Temporary:     from.Temporary,
			Rules:         from.Rules,
			Rollout:       promotedRollout(from.Rollout, stored, now),
			StartsAt:      from.StartsAt,
			EndsAt:        from.EndsAt,
			Version:       to.Version,
			UpdatedBy:     &command.UserId,
		}
		if !exists {
			flag.Version, flag.UpdatedBy, flag.CreatedBy, flag.CreatedAt = 1, nil, command.UserId, now
		}
		flag, err = s.validate(ctx, flag, from.Rules)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", promotion.Key, err)
		}
		if err := validateFlagRollout(ctx, s.attributes, command.Access.ProjectId, flag.Rollout, stored); err != nil {
			return nil, fmt.Errorf("%s: %w", promotion.Key, err)
		}
		promoted = append(promoted, flag)
	}
	written := make([]domain.Flag, 0, len(promoted))
	for _, flag := range promoted {
		saved, err := s.writePromoted(ctx, flag, command.UserId)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", flag.Key, err)
		}
		written = append(written, saved)
	}
	return written, nil
}

func (s *FlagDomainService) promotionEnvironments(ctx context.Context, access domain.Access, sourceId uint64, targetId uint64) (domain.Environment, domain.Environment, error) {
	if sourceId == targetId {
		return domain.Environment{}, domain.Environment{}, fmt.Errorf("%w: source_environment_id must be another environment", domain.ErrInvalidInput)
	}
	environments, err := s.environments.FindByProject(ctx, access.ProjectId)
	if err != nil {
		return domain.Environment{}, domain.Environment{}, err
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
		return domain.Environment{}, domain.Environment{}, fmt.Errorf("%w: unknown environment %d", domain.ErrInvalidInput, sourceId)
	}
	if target == nil {
		return domain.Environment{}, domain.Environment{}, domain.ErrNotFound
	}
	if err := decide(access, domain.EnvironmentRead, domain.EnvironmentResource(access.ProjectKey, source.Key)); err != nil {
		return domain.Environment{}, domain.Environment{}, err
	}
	return *source, *target, nil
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

func (s *FlagDomainService) writePromoted(ctx context.Context, flag domain.Flag, userId uint64) (domain.Flag, error) {
	if flag.Id == 0 {
		created, err := s.flags.Create(ctx, flag)
		if err != nil {
			return domain.Flag{}, err
		}
		return created, s.saveVersion(ctx, created)
	}
	updated, err := s.update(ctx, flag)
	if err != nil {
		return domain.Flag{}, err
	}
	return s.flags.Patch(ctx, updated.EnvironmentId, updated.Id, domain.FlagPatch{Tags: flag.Tags, Temporary: &flag.Temporary}, userId)
}

func flagsByKey(flags []domain.Flag) map[string]domain.Flag {
	byKey := make(map[string]domain.Flag, len(flags))
	for _, flag := range flags {
		byKey[flag.Key] = flag
	}
	return byKey
}

func (s *FlagDomainService) Delete(ctx context.Context, command domain.DeleteFlagCommand) error {
	_, err := s.flags.Delete(ctx, command.EnvironmentId, command.FlagId, command.UserId)
	return err
}

func (s *FlagDomainService) validate(ctx context.Context, flag domain.Flag, stored []domain.FlagRule) (domain.Flag, error) {
	name, err := validateName(flag.Name)
	if err != nil {
		return domain.Flag{}, err
	}
	rules, err := s.validateRules(ctx, flag.Type, flag.Rules, stored)
	if err != nil {
		return domain.Flag{}, err
	}
	if flag.EndsAt != nil && !flag.EndsAt.After(flag.StartsAt) {
		return domain.Flag{}, fmt.Errorf("%w: ends_at must be after starts_at", domain.ErrInvalidInput)
	}
	flag.Name, flag.Rules = name, rules
	return flag, nil
}

func (s *FlagDomainService) validateRules(ctx context.Context, flagType domain.FlagType, rules []domain.FlagRule, stored []domain.FlagRule) ([]domain.FlagRule, error) {
	if len(rules) > maxFlagRules {
		return nil, fmt.Errorf("%w: a flag has at most %d rules", domain.ErrInvalidInput, maxFlagRules)
	}
	unused := make(map[string]bool, len(stored))
	for _, rule := range stored {
		unused[rule.Id] = true
	}
	validated := make([]domain.FlagRule, 0, len(rules))
	for i, rule := range rules {
		switch {
		case rule.Id == "":
			rule.Id = newKey()
		case unused[rule.Id]:
			delete(unused, rule.Id)
		default:
			return nil, fmt.Errorf("rule %d: %w: id %q isn't one of the flag's rules", i+1, domain.ErrInvalidInput, rule.Id)
		}
		value, err := validateFlagValue(flagType, rule.Value)
		if err != nil {
			return nil, fmt.Errorf("rule %d: %w", i+1, err)
		}
		var expression *string
		if rule.Expression != nil {
			if trimmed := strings.TrimSpace(*rule.Expression); trimmed != "" {
				if err := s.engine.Validate(ctx, trimmed); err != nil {
					return nil, fmt.Errorf("rule %d: %w", i+1, err)
				}
				expression = &trimmed
			}
		}
		if expression == nil && i != len(rules)-1 {
			return nil, fmt.Errorf("rule %d: %w: only the last rule can leave out the expression", i+1, domain.ErrInvalidInput)
		}
		validated = append(validated, domain.FlagRule{Id: rule.Id, Expression: expression, Value: value})
	}
	return validated, nil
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
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(value)); err != nil {
		return "", err
	}
	return compact.String(), nil
}
