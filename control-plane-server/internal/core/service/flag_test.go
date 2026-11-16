package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeFlags struct {
	flags               map[uint64]domain.Flag
	environments        *fakeEnvironments
	searched            []uint64
	filter              domain.FlagFilter
	tags                []string
	compared            []any
	nextId              uint64
	updateErr           error
	deletedEnvironments []uint64
	deletedProjects     []uint64
	stale               []uint64
	createdMany         int
	updatedPromoted     int
}

func (f *fakeFlags) CreateMany(ctx context.Context, flags []domain.Flag) ([]domain.Flag, error) {
	f.createdMany++
	created := []domain.Flag{}
	for _, flag := range flags {
		stored, err := f.Create(ctx, flag)
		if err != nil {
			return nil, err
		}
		created = append(created, stored)
	}
	return created, nil
}

func (f *fakeFlags) UpdatePromoted(ctx context.Context, flags []domain.Flag) ([]domain.Flag, error) {
	f.updatedPromoted++
	updated := []domain.Flag{}
	for _, flag := range flags {
		if slices.Contains(f.stale, flag.Id) {
			continue
		}
		stored, err := f.Update(ctx, flag)
		if errors.Is(err, domain.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		stored.Tags, stored.Temporary = flag.Tags, flag.Temporary
		f.flags[stored.Id] = stored
		updated = append(updated, stored)
	}
	return updated, nil
}

func (f *fakeFlags) Create(_ context.Context, flag domain.Flag) (domain.Flag, error) {
	for _, stored := range f.flags {
		if !stored.IsDeleted && stored.EnvironmentId == flag.EnvironmentId && stored.Key == flag.Key {
			return domain.Flag{}, domain.ErrFlagKeyTaken
		}
	}
	f.nextId++
	flag.Id = f.nextId
	f.flags[flag.Id] = flag
	return flag, nil
}

func (f *fakeFlags) FindByEnvironment(_ context.Context, _ uint64, filter domain.FlagFilter, _ domain.PageRequest) (domain.Page[domain.FlagSummary], error) {
	f.filter = filter
	return domain.Page[domain.FlagSummary]{}, nil
}

func (f *fakeFlags) FindTags(context.Context, uint64) ([]string, error) {
	return f.tags, nil
}

func (f *fakeFlags) FindByIds(_ context.Context, environmentId uint64, ids []uint64) ([]domain.Flag, error) {
	flags := []domain.Flag{}
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if stored, ok := f.flags[id]; ok && !stored.IsDeleted && stored.EnvironmentId == environmentId {
			flags = append(flags, stored)
		}
	}
	return flags, nil
}

func (f *fakeFlags) FindActiveByEnvironment(_ context.Context, environmentId uint64) ([]domain.Flag, error) {
	flags := []domain.Flag{}
	for _, id := range slices.Sorted(maps.Keys(f.flags)) {
		if stored := f.flags[id]; !stored.IsDeleted && stored.ArchivedAt == nil && stored.EnvironmentId == environmentId {
			flags = append(flags, stored)
		}
	}
	return flags, nil
}

func (f *fakeFlags) FindById(_ context.Context, environmentId uint64, id uint64) (domain.Flag, error) {
	stored, ok := f.flags[id]
	if !ok || stored.IsDeleted || stored.EnvironmentId != environmentId {
		return domain.Flag{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeFlags) FindByKeys(_ context.Context, environmentId uint64, keys []string) ([]domain.Flag, error) {
	flags := []domain.Flag{}
	for _, id := range slices.Sorted(maps.Keys(f.flags)) {
		if stored := f.flags[id]; !stored.IsDeleted && stored.EnvironmentId == environmentId && slices.Contains(keys, stored.Key) {
			flags = append(flags, stored)
		}
	}
	return flags, nil
}

func (f *fakeFlags) FindComparison(ctx context.Context, sourceEnvironmentId uint64, targetEnvironmentId uint64, differs bool, at time.Time, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	f.compared = []any{sourceEnvironmentId, targetEnvironmentId, differs, at}
	result := domain.Page[domain.Flag]{Items: []domain.Flag{}}
	for _, id := range slices.Sorted(maps.Keys(f.flags)) {
		source := f.flags[id]
		if source.IsDeleted || source.EnvironmentId != sourceEnvironmentId || source.ArchivedAt != nil || id <= page.Cursor {
			continue
		}
		targets, _ := f.FindByKeys(ctx, targetEnvironmentId, []string{source.Key})
		if differs && len(targets) == 1 && targets[0].Name == source.Name && reflect.DeepEqual(targets[0].Rules, source.Rules) {
			continue
		}
		if len(result.Items) == page.Limit {
			result.NextCursor = &result.Items[page.Limit-1].Id
			break
		}
		result.Items = append(result.Items, source)
	}
	return result, nil
}

func (f *fakeFlags) FindByAttribute(_ context.Context, environmentIds []uint64, path string, segmentKeys []string, page domain.PageRequest) (domain.Page[domain.FlagRef], error) {
	f.searched = environmentIds
	return f.page(environmentIds, page, func(flag domain.Flag) bool {
		return slices.Contains(flag.AttributePaths, path) || slices.ContainsFunc(flag.SegmentKeys, func(key string) bool { return slices.Contains(segmentKeys, key) })
	}), nil
}

func (f *fakeFlags) FindBySegment(_ context.Context, environmentIds []uint64, key string, page domain.PageRequest) (domain.Page[domain.FlagRef], error) {
	f.searched = environmentIds
	return f.page(environmentIds, page, func(flag domain.Flag) bool { return slices.Contains(flag.SegmentKeys, key) }), nil
}

func (f *fakeFlags) FindEnvironmentIdsBySegment(_ context.Context, environmentIds []uint64, key string) ([]uint64, error) {
	f.searched = environmentIds
	using := []uint64{}
	for _, flag := range f.flags {
		if !flag.IsDeleted && slices.Contains(environmentIds, flag.EnvironmentId) && slices.Contains(flag.SegmentKeys, key) && !slices.Contains(using, flag.EnvironmentId) {
			using = append(using, flag.EnvironmentId)
		}
	}
	slices.Sort(using)
	return using, nil
}

func (f *fakeFlags) page(environmentIds []uint64, page domain.PageRequest, matches func(domain.Flag) bool) domain.Page[domain.FlagRef] {
	result := domain.Page[domain.FlagRef]{Items: []domain.FlagRef{}}
	for _, id := range slices.Sorted(maps.Keys(f.flags)) {
		flag := f.flags[id]
		if flag.IsDeleted || id <= page.Cursor || !slices.Contains(environmentIds, flag.EnvironmentId) || !matches(flag) {
			continue
		}
		if len(result.Items) == page.Limit {
			cursor := result.Items[page.Limit-1].Id
			result.NextCursor = &cursor
			break
		}
		environmentKey := f.environments.environments[flag.EnvironmentId].Key
		result.Items = append(result.Items, domain.FlagRef{Id: flag.Id, Key: flag.Key, Name: flag.Name, EnvironmentId: flag.EnvironmentId, EnvironmentKey: environmentKey})
	}
	return result
}

func (f *fakeFlags) Update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	if f.updateErr != nil {
		return domain.Flag{}, f.updateErr
	}
	stored, err := f.FindById(ctx, flag.EnvironmentId, flag.Id)
	if err != nil || stored.Version != flag.Version || stored.ArchivedAt != nil {
		return domain.Flag{}, domain.ErrNotFound
	}
	stored.Name, stored.Description, stored.Rules = flag.Name, flag.Description, flag.Rules
	stored.Rollout, stored.SegmentKeys, stored.AttributePaths = flag.Rollout, flag.SegmentKeys, flag.AttributePaths
	stored.StartsAt, stored.EndsAt, stored.UpdatedBy = flag.StartsAt, flag.EndsAt, flag.UpdatedBy
	stored.UpdatedAt = new(now.Add(time.Minute))
	stored.Version++
	f.flags[stored.Id] = stored
	return stored, nil
}

func (f *fakeFlags) Patch(ctx context.Context, environmentId uint64, id uint64, patch domain.FlagPatch, updatedBy uint64) (domain.Flag, error) {
	stored, err := f.FindById(ctx, environmentId, id)
	if err != nil || stored.ArchivedAt != nil {
		return domain.Flag{}, domain.ErrNotFound
	}
	if patch.Enabled != nil {
		stored.Enabled = *patch.Enabled
	}
	if patch.Tags != nil {
		stored.Tags = patch.Tags
	}
	if patch.Temporary != nil {
		stored.Temporary = *patch.Temporary
	}
	stored.UpdatedBy = &updatedBy
	f.flags[id] = stored
	return stored, nil
}

func (f *fakeFlags) Archive(_ context.Context, environmentId uint64, ids []uint64, archivedBy uint64) ([]domain.Flag, error) {
	archived := []domain.Flag{}
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if stored, ok := f.flags[id]; ok && stored.EnvironmentId == environmentId && stored.ArchivedAt == nil {
			stored.ArchivedAt, stored.UpdatedBy = new(now), &archivedBy
			f.flags[id] = stored
			archived = append(archived, stored)
		}
	}
	return archived, nil
}

func (f *fakeFlags) Unarchive(_ context.Context, environmentId uint64, ids []uint64, unarchivedBy uint64) ([]domain.Flag, error) {
	unarchived := []domain.Flag{}
	for _, id := range slices.Sorted(slices.Values(ids)) {
		if stored, ok := f.flags[id]; ok && stored.EnvironmentId == environmentId && stored.ArchivedAt != nil {
			stored.ArchivedAt, stored.UpdatedBy = nil, &unarchivedBy
			f.flags[id] = stored
			unarchived = append(unarchived, stored)
		}
	}
	return unarchived, nil
}

func (f *fakeFlags) Delete(ctx context.Context, environmentId uint64, id uint64, deletedBy uint64) (domain.Flag, error) {
	stored, err := f.FindById(ctx, environmentId, id)
	if err != nil {
		return domain.Flag{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.flags[id] = stored
	return stored, nil
}

func (f *fakeFlags) DeleteByEnvironment(_ context.Context, environmentId uint64, _ uint64) error {
	f.deletedEnvironments = append(f.deletedEnvironments, environmentId)
	return nil
}

func (f *fakeFlags) DeleteByProjects(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

type fakeFlagVersions struct {
	versions []domain.FlagVersion
	creates  int
}

func (f *fakeFlagVersions) Create(_ context.Context, versions []domain.FlagVersion) error {
	f.creates++
	for _, version := range versions {
		for _, stored := range f.versions {
			if stored.FlagId == version.FlagId && stored.Version == version.Version {
				return errors.New("duplicate flag version")
			}
		}
		f.versions = append(f.versions, version)
	}
	return nil
}

func (f *fakeFlagVersions) FindByFlag(_ context.Context, flagId uint64, _ domain.PageRequest) (domain.Page[domain.FlagVersionWithAuthor], error) {
	result := domain.Page[domain.FlagVersionWithAuthor]{Items: []domain.FlagVersionWithAuthor{}}
	for _, version := range slices.Backward(f.versions) {
		if version.FlagId == flagId {
			result.Items = append(result.Items, domain.FlagVersionWithAuthor{Version: version.Version, Snapshot: version.Snapshot, CreatedAt: version.CreatedAt})
		}
	}
	return result, nil
}

func (f *fakeFlagVersions) FindByVersion(_ context.Context, flagId uint64, version uint64) (domain.FlagVersion, error) {
	for _, stored := range f.versions {
		if stored.FlagId == flagId && stored.Version == version {
			return stored, nil
		}
	}
	return domain.FlagVersion{}, domain.ErrNotFound
}

type fakeEngine struct {
	inspected  []string
	attributes map[string][]domain.RuleAttribute
	evaluation domain.RuleEvaluation
	input      *domain.EvaluationInput
	rollout    domain.RolloutEvaluation
}

func (f *fakeEngine) Inspect(_ context.Context, rule string) (domain.RuleInspection, error) {
	f.inspected = append(f.inspected, rule)
	if strings.HasSuffix(rule, ">") {
		return domain.RuleInspection{}, domain.ErrInvalidRule
	}
	keys := []string{}
	for _, match := range segmentReference.FindAllStringSubmatch(rule, -1) {
		keys = append(keys, match[1])
	}
	return domain.RuleInspection{Attributes: f.attributes[rule], Segments: keys}, nil
}

func (f *fakeEngine) Evaluate(_ context.Context, input domain.EvaluationInput) domain.RuleEvaluation {
	f.input = &input
	evaluation := f.evaluation
	if evaluation.Rules == nil {
		for _, rule := range input.Rules {
			evaluation.Rules = append(evaluation.Rules, domain.RuleResult{Id: rule.Id})
		}
	}
	if input.Rollout != nil {
		evaluation.Rollout = &f.rollout
	}
	return evaluation
}

var segmentReference = regexp.MustCompile(`in segment "([^"]*)"`)

type flagFixture struct {
	svc          *FlagDomainService
	flags        *fakeFlags
	versions     *fakeFlagVersions
	environments *fakeEnvironments
	attributes   *fakeContextAttributes
	segments     *fakeSegments
	engine       *fakeEngine
}

func newFlagFixture() flagFixture {
	f := flagFixture{
		flags:    &fakeFlags{flags: map[uint64]domain.Flag{}},
		versions: &fakeFlagVersions{},
		environments: &fakeEnvironments{environments: map[uint64]domain.Environment{
			4: {Id: 4, ProjectId: 5, Key: "production"},
			6: {Id: 6, ProjectId: 5, Key: "staging"},
		}},
		attributes: identifierAttributes(),
		segments:   segmentsOf(domain.Segment{Id: 1, ProjectId: 5, Key: "beta-riders", Expression: `Rider.beta == true`, Version: 1}),
		engine:     &fakeEngine{},
	}
	f.svc = NewFlagDomainService(f.flags, f.versions, f.environments, f.attributes, f.segments, f.engine)
	f.svc.now = func() time.Time { return now }
	return f
}

func createFlagCommand(key string, flagType domain.FlagType, value string) domain.CreateFlagCommand {
	return domain.CreateFlagCommand{UserId: 3, EnvironmentId: 4, Key: key, Name: "Dark mode", Type: flagType, Rules: []domain.FlagRule{{Value: value}}}
}

var targetedRule = domain.FlagRule{Expression: new("Rider.age > 20"), Value: "true"}

func TestCreateFlag(t *testing.T) {
	tests := []struct {
		name      string
		flagType  domain.FlagType
		value     string
		wantValue string
	}{
		{"boolean", domain.BOOLEAN, "true", "true"},
		{"string", domain.STRING, `"blue"`, `"blue"`},
		{"number", domain.NUMBER, " 4.5 ", "4.5"},
		{"json object", domain.JSON, `{ "colors": ["red", "blue"] }`, `{"colors":["red","blue"]}`},
		{"json array", domain.JSON, `[1, 2]`, `[1,2]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			flag, err := f.svc.Create(context.Background(), createFlagCommand("dark-mode_1", tt.flagType, tt.value))
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if flag.Key != "dark-mode_1" || flag.Type != tt.flagType || flag.EnvironmentId != 4 || flag.CreatedBy != 3 {
				t.Fatalf("flag = %+v, want key dark-mode_1 in environment 4", flag)
			}
			if len(flag.Rules) != 1 || flag.Rules[0].Value != tt.wantValue || flag.Rules[0].Expression != nil || flag.Rules[0].Id == "" {
				t.Fatalf("rules = %+v, want one rule with an id, no expression and value %s", flag.Rules, tt.wantValue)
			}
			if flag.Version != 1 || !flag.StartsAt.Equal(now) || len(f.engine.inspected) != 0 {
				t.Fatalf("flag = %+v, inspected = %v, want version 1 starting now with nothing inspected", flag, f.engine.inspected)
			}
		})
	}
}

func TestCreateFlag_RulesAndSchedule(t *testing.T) {
	f := newFlagFixture()
	startsAt, endsAt := now.Add(time.Hour), now.Add(2*time.Hour)
	command := createFlagCommand("checkout", domain.STRING, "")
	command.Name, command.StartsAt, command.EndsAt = "  Checkout ", &startsAt, &endsAt
	command.Rules = []domain.FlagRule{
		{Expression: new(`  Rider.city == "Bangalore" `), Value: `"blue"`},
		{Expression: new("Rider.age > 60"), Value: `"large-text"`},
		{Expression: new("  "), Value: `"classic"`},
	}

	flag, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if flag.Name != "Checkout" || !flag.StartsAt.Equal(startsAt) || !flag.EndsAt.Equal(endsAt) {
		t.Fatalf("flag = %+v, want the trimmed name and the given schedule", flag)
	}
	if len(flag.Rules) != 3 || *flag.Rules[0].Expression != `Rider.city == "Bangalore"` || flag.Rules[0].Value != `"blue"` ||
		*flag.Rules[1].Expression != "Rider.age > 60" || flag.Rules[2].Expression != nil || flag.Rules[2].Value != `"classic"` {
		t.Fatalf("rules = %+v, want the trimmed expressions in order with a catch-all last", flag.Rules)
	}
	ids := map[string]bool{}
	for _, rule := range flag.Rules {
		ids[rule.Id] = true
	}
	if len(ids) != 3 || ids[""] {
		t.Fatalf("rules = %+v, want three distinct ids", flag.Rules)
	}
	if len(f.engine.inspected) < 2 || !reflect.DeepEqual(f.engine.inspected[:2], []string{`Rider.city == "Bangalore"`, "Rider.age > 60"}) {
		t.Fatalf("inspected = %v, want the two trimmed expressions checked first", f.engine.inspected)
	}

	command.Key, command.Rules = "untargeted", nil
	if flag, err := f.svc.Create(context.Background(), command); err != nil || flag.Rules == nil || len(flag.Rules) != 0 {
		t.Fatalf("Create without rules = %+v, %v, want an empty list", flag, err)
	}
	most := createFlagCommand("most", domain.BOOLEAN, "")
	most.Rules = repeated(targetedRule, maxFlagRules)
	if _, err := f.svc.Create(context.Background(), most); err != nil {
		t.Fatalf("Create with %d rules: %v", maxFlagRules, err)
	}
}

func TestCreateFlag_TagsAndTemporary(t *testing.T) {
	f := newFlagFixture()
	command := createFlagCommand("checkout", domain.BOOLEAN, "true")
	command.Tags, command.Temporary = []string{"pricing", "checkout", strings.Repeat("x", 64)}, new(false)

	flag, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !slices.Equal(flag.Tags, []string{"checkout", "pricing", strings.Repeat("x", 64)}) || flag.Temporary {
		t.Fatalf("flag = %+v, want its tags sorted and permanent", flag)
	}
	if !slices.Equal(command.Tags, []string{"pricing", "checkout", strings.Repeat("x", 64)}) {
		t.Fatalf("command tags = %v, want them left as sent", command.Tags)
	}

	untagged := createFlagCommand("untagged", domain.BOOLEAN, "true")
	flag, err = f.svc.Create(context.Background(), untagged)
	if err != nil || flag.Tags == nil || len(flag.Tags) != 0 || !flag.Temporary {
		t.Fatalf("Create without tags or a mark = %+v, %v, want an empty list and temporary", flag, err)
	}
	most := createFlagCommand("most", domain.BOOLEAN, "true")
	most.Tags = numberedTags(maxFlagTags)
	if _, err := f.svc.Create(context.Background(), most); err != nil {
		t.Fatalf("Create with %d tags: %v", maxFlagTags, err)
	}
}

func TestCreateFlag_RuleErrorsNameTheRule(t *testing.T) {
	tests := []struct {
		name  string
		rules []domain.FlagRule
		want  string
	}{
		{"value of another type", []domain.FlagRule{{Expression: new("Rider.age > 20"), Value: "true"}, {Value: `"yes"`}}, "rule 2: "},
		{"missing value", []domain.FlagRule{targetedRule, {}}, "rule 2: invalid input: value is required"},
		{"malformed expression", append(repeated(targetedRule, 2), domain.FlagRule{Expression: new("Rider.age >"), Value: "true"}), "rule 3: "},
		{"catch-all before the last", []domain.FlagRule{{Value: "true"}, {Expression: new("Rider.age > 20"), Value: "false"}}, "rule 1: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			command := createFlagCommand("dark", domain.BOOLEAN, "true")
			command.Rules = tt.rules
			if _, err := f.svc.Create(context.Background(), command); err == nil || !strings.HasPrefix(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to start with %q", err, tt.want)
			}
		})
	}
}

func withEscapes(value string) string {
	return strings.ReplaceAll(value, "U+", `\u`)
}

func TestValidateFlagValue_Surrogates(t *testing.T) {
	refused := []struct {
		flagType domain.FlagType
		value    string
	}{
		{domain.STRING, `"U+D800"`},
		{domain.STRING, `"U+DC00"`},
		{domain.STRING, `"U+d800"`},
		{domain.STRING, `"aU+D800b"`},
		{domain.STRING, `"U+D83DU+0041"`},
		{domain.STRING, `"U+D83D U+DE00"`},
		{domain.STRING, `"U+DE00U+D83D"`},
		{domain.STRING, `"U+D800U+D83DU+DE00"`},
		{domain.STRING, `"U+D83DU+DE00U+D800"`},
		{domain.STRING, `"\\U+D800"`},
		{domain.JSON, `{"a":["U+D800"]}`},
		{domain.JSON, `{"U+D800":1}`},
	}
	for _, tt := range refused {
		value := withEscapes(tt.value)
		if _, err := validateFlagValue(tt.flagType, value); !errors.Is(err, domain.ErrInvalidInput) || !strings.Contains(err.Error(), "unpaired surrogate") {
			t.Fatalf("validateFlagValue(%s) = %v, want the surrogate refused", value, err)
		}
	}

	accepted := []struct {
		flagType domain.FlagType
		value    string
	}{
		{domain.STRING, `"U+D83DU+DE00"`},
		{domain.STRING, `"U+d83dU+de00"`},
		{domain.STRING, `"U+0041"`},
		{domain.STRING, `"U+FFFD"`},
		{domain.STRING, `"\\ud800"`},
		{domain.STRING, `"\\\\ud800"`},
		{domain.STRING, `"a\nb\""`},
		{domain.JSON, `{"U+D83DU+DE00":["U+D83DU+DE00"]}`},
	}
	for _, tt := range accepted {
		value := withEscapes(tt.value)
		if got, err := validateFlagValue(tt.flagType, value); err != nil || got != value {
			t.Fatalf("validateFlagValue(%s) = %s, %v, want it accepted as sent", value, got, err)
		}
	}
}

func TestCreateFlag_UnpairedSurrogateNamesTheRule(t *testing.T) {
	f := newFlagFixture()
	command := createFlagCommand("dark", domain.STRING, `"blue"`)
	command.Rules = []domain.FlagRule{{Expression: new("Rider.age > 20"), Value: `"blue"`}, {Value: withEscapes(`"U+D800"`)}}

	_, err := f.svc.Create(context.Background(), command)
	if err == nil || err.Error() != "rule 2: invalid input: value can't contain an unpaired surrogate escape" {
		t.Fatalf("err = %v, want rule 2's surrogate refused", err)
	}
	if len(f.flags.flags) != 0 {
		t.Fatalf("created %d flags, want 0", len(f.flags.flags))
	}
}

func TestCreateFlag_Invalid(t *testing.T) {
	before := now.Add(-time.Hour)
	tests := []struct {
		name    string
		command domain.CreateFlagCommand
		want    error
	}{
		{"key with a space", createFlagCommand("dark mode", domain.BOOLEAN, "true"), domain.ErrInvalidInput},
		{"key with uppercase", createFlagCommand("DarkMode", domain.BOOLEAN, "true"), domain.ErrInvalidInput},
		{"key too long", createFlagCommand(strings.Repeat("x", 65), domain.BOOLEAN, "true"), domain.ErrInvalidInput},
		{"unknown type", createFlagCommand("dark", "DATE", `"2026-10-25"`), domain.ErrInvalidInput},
		{"value not JSON", createFlagCommand("dark", domain.STRING, "blue"), domain.ErrInvalidInput},
		{"null value", createFlagCommand("dark", domain.BOOLEAN, "null"), domain.ErrInvalidInput},
		{"boolean as a string", createFlagCommand("dark", domain.BOOLEAN, `"true"`), domain.ErrInvalidInput},
		{"number as a string", createFlagCommand("dark", domain.NUMBER, `"4"`), domain.ErrInvalidInput},
		{"string as a number", createFlagCommand("dark", domain.STRING, "4"), domain.ErrInvalidInput},
		{"json as a string", createFlagCommand("dark", domain.JSON, `"{}"`), domain.ErrInvalidInput},
		{"blank name", domain.CreateFlagCommand{Key: "dark", Name: " ", Type: domain.BOOLEAN}, domain.ErrInvalidInput},
		{"malformed expression", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Rules: []domain.FlagRule{{Expression: new("Rider.age >"), Value: "true"}}}, domain.ErrInvalidRule},
		{"rule without value", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Rules: []domain.FlagRule{{Expression: new("Rider.age > 20")}}}, domain.ErrInvalidInput},
		{"catch-all before the last", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Rules: []domain.FlagRule{{Value: "true"}, {Value: "false"}}}, domain.ErrInvalidInput},
		{"rule id on create", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Rules: []domain.FlagRule{{Id: "made-up", Value: "true"}}}, domain.ErrInvalidInput},
		{"too many rules", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Rules: repeated(targetedRule, maxFlagRules+1)}, domain.ErrInvalidInput},
		{"ends before it starts", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, EndsAt: &before}, domain.ErrInvalidInput},
		{"ends when it starts", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, EndsAt: &now}, domain.ErrInvalidInput},
		{"tag with a space", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Tags: []string{"check out"}}, domain.ErrInvalidInput},
		{"empty tag", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Tags: []string{""}}, domain.ErrInvalidInput},
		{"tag too long", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Tags: []string{strings.Repeat("x", 65)}}, domain.ErrInvalidInput},
		{"repeated tag", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Tags: []string{"beta", "pricing", "beta"}}, domain.ErrInvalidInput},
		{"too many tags", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.BOOLEAN, Tags: numberedTags(maxFlagTags + 1)}, domain.ErrInvalidInput},
		{"value over 32 KiB", createFlagCommand("dark", domain.STRING, `"`+strings.Repeat("x", maxRuleValueBytes)+`"`), domain.ErrInvalidInput},
		{"rules over 64 KiB together", domain.CreateFlagCommand{Key: "dark", Name: "Dark mode", Type: domain.STRING, Rules: repeated(domain.FlagRule{Expression: new("Rider.age > 20"), Value: `"` + strings.Repeat("x", 30*1024) + `"`}, 3)}, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			_, err := f.svc.Create(context.Background(), tt.command)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(f.flags.flags) != 0 {
				t.Fatalf("created %d flags, want 0", len(f.flags.flags))
			}
		})
	}
}

func TestCreateFlag_RulesAtTheSizeCaps(t *testing.T) {
	f := newFlagFixture()
	command := createFlagCommand("dark", domain.STRING, `"`+strings.Repeat("x", maxRuleValueBytes-2)+`"`)
	if _, err := f.svc.Create(context.Background(), command); err != nil {
		t.Fatalf("Create with a value of %d bytes = %v, want it accepted", maxRuleValueBytes, err)
	}

	expression := "Rider.age > 20"
	value := `"` + strings.Repeat("x", maxRuleValueBytes-len(expression)-2) + `"`
	rule := domain.FlagRule{Expression: new(expression), Value: value}
	command = domain.CreateFlagCommand{Key: "wide", Name: "Wide", Type: domain.STRING, Rules: repeated(rule, maxFlagRulesBytes/maxRuleValueBytes)}
	if _, err := f.svc.Create(context.Background(), command); err != nil {
		t.Fatalf("Create with rules of %d bytes together = %v, want it accepted", maxFlagRulesBytes, err)
	}
}

func TestCreateFlag_KeyTaken(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	if _, err := f.svc.Create(context.Background(), createFlagCommand("dark", domain.STRING, `"on"`)); !errors.Is(err, domain.ErrFlagKeyTaken) {
		t.Fatalf("duplicate Create err = %v, want %v", err, domain.ErrFlagKeyTaken)
	}
	other := createFlagCommand("dark", domain.BOOLEAN, "true")
	other.EnvironmentId = 5
	if _, err := f.svc.Create(context.Background(), other); err != nil {
		t.Fatalf("Create in another environment: %v", err)
	}
	if _, err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "false")); err != nil {
		t.Fatalf("Create after deleting the key's flag: %v", err)
	}
}

func updateFlagCommand(flagId uint64, version uint64, value string) domain.UpdateFlagCommand {
	return domain.UpdateFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: flagId, Version: version, Name: "Night mode", Rules: []domain.FlagRule{{Value: value}}, StartsAt: now}
}

func TestUpdateFlag(t *testing.T) {
	f := newFlagFixture()
	command := createFlagCommand("dark", domain.JSON, "")
	command.Rules = []domain.FlagRule{{Expression: new("Rider.age > 20"), Value: `{"a": 1}`}, {Value: "[0]"}}
	created, _ := f.svc.Create(context.Background(), command)

	update := updateFlagCommand(created.Id, 1, "")
	update.Rules = []domain.FlagRule{{Id: created.Rules[1].Id, Expression: new(`Rider.city == "Pune"`), Value: `[ 1 ]`}, {Value: "[2]"}}
	updated, err := f.svc.Update(context.Background(), update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Night mode" || *updated.UpdatedBy != 6 {
		t.Fatalf("updated = %+v, want the new fields", updated)
	}
	if len(updated.Rules) != 2 || updated.Rules[0].Id != created.Rules[1].Id || *updated.Rules[0].Expression != `Rider.city == "Pune"` || updated.Rules[0].Value != "[1]" {
		t.Fatalf("rules = %+v, want the kept rule first with its id and new fields", updated.Rules)
	}
	if added := updated.Rules[1]; added.Id == "" || added.Id == created.Rules[0].Id || added.Id == created.Rules[1].Id || added.Expression != nil || added.Value != "[2]" {
		t.Fatalf("rules = %+v, want the added catch-all last with a new id", updated.Rules)
	}
	if updated.Key != "dark" || updated.Type != domain.JSON || updated.Version != 2 {
		t.Fatalf("updated = %+v, want the original key and type at version 2", updated)
	}

	cleared := updateFlagCommand(created.Id, 2, "")
	cleared.Rules = []domain.FlagRule{}
	if updated, err := f.svc.Update(context.Background(), cleared); err != nil || len(updated.Rules) != 0 {
		t.Fatalf("Update with no rules = %+v, %v, want none", updated, err)
	}
}

func TestUpdateFlag_Rejected(t *testing.T) {
	before := now.Add(-time.Hour)
	tests := []struct {
		name      string
		command   func(created domain.Flag) domain.UpdateFlagCommand
		updateErr error
		want      error
	}{
		{"stale version", func(f domain.Flag) domain.UpdateFlagCommand { return updateFlagCommand(f.Id, 2, "false") }, nil, domain.ErrFlagChanged},
		{"changed during the update", func(f domain.Flag) domain.UpdateFlagCommand { return updateFlagCommand(f.Id, 1, "false") }, domain.ErrNotFound, domain.ErrFlagChanged},
		{"value of another type", func(f domain.Flag) domain.UpdateFlagCommand { return updateFlagCommand(f.Id, 1, `"false"`) }, nil, domain.ErrInvalidInput},
		{"another environment", func(f domain.Flag) domain.UpdateFlagCommand {
			c := updateFlagCommand(f.Id, 1, "false")
			c.EnvironmentId = 5
			return c
		}, nil, domain.ErrNotFound},
		{"missing flag", func(f domain.Flag) domain.UpdateFlagCommand { return updateFlagCommand(f.Id+1, 1, "false") }, nil, domain.ErrNotFound},
		{"malformed expression", func(f domain.Flag) domain.UpdateFlagCommand {
			c := updateFlagCommand(f.Id, 1, "false")
			c.Rules = []domain.FlagRule{{Expression: new("Rider.age >"), Value: "false"}}
			return c
		}, nil, domain.ErrInvalidRule},
		{"unknown rule id", func(f domain.Flag) domain.UpdateFlagCommand {
			c := updateFlagCommand(f.Id, 1, "false")
			c.Rules = []domain.FlagRule{{Id: "made-up", Value: "false"}}
			return c
		}, nil, domain.ErrInvalidInput},
		{"repeated rule id", func(f domain.Flag) domain.UpdateFlagCommand {
			c := updateFlagCommand(f.Id, 1, "false")
			c.Rules = []domain.FlagRule{{Id: f.Rules[0].Id, Expression: new("Rider.age > 20"), Value: "false"}, {Id: f.Rules[0].Id, Value: "true"}}
			return c
		}, nil, domain.ErrInvalidInput},
		{"too many rules", func(f domain.Flag) domain.UpdateFlagCommand {
			c := updateFlagCommand(f.Id, 1, "false")
			c.Rules = repeated(targetedRule, maxFlagRules+1)
			return c
		}, nil, domain.ErrInvalidInput},
		{"ends before it starts", func(f domain.Flag) domain.UpdateFlagCommand {
			c := updateFlagCommand(f.Id, 1, "false")
			c.EndsAt = &before
			return c
		}, nil, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))
			f.flags.updateErr = tt.updateErr

			_, err := f.svc.Update(context.Background(), tt.command(created))
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if stored := f.flags.flags[created.Id]; stored.Version != 1 || len(stored.Rules) != 1 || stored.Rules[0].Value != "true" {
				t.Fatalf("stored = %+v, want it unchanged", stored)
			}
			if len(f.versions.versions) != 1 {
				t.Fatalf("versions = %+v, want only the first", f.versions.versions)
			}
		})
	}
}

func versionedFlagFixture(t *testing.T) (flagFixture, domain.Flag, domain.Flag) {
	t.Helper()
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "")
	command.Description = new("Dark")
	command.Rules = []domain.FlagRule{{Expression: new("Rider.age > 20"), Value: "true"}, {Value: "false"}}
	created, _ := f.svc.Create(ctx, command)
	if _, err := f.svc.Patch(ctx, domain.PatchFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id, Patch: domain.FlagPatch{Enabled: new(true)}}); err != nil {
		t.Fatalf("Patch: %v", err)
	}
	update := updateFlagCommand(created.Id, 1, "true")
	update.StartsAt, update.EndsAt = now.Add(time.Hour), new(now.Add(2*time.Hour))
	updated, err := f.svc.Update(ctx, update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	return f, created, updated
}

func TestFlagVersions_SavedOnCreateAndUpdate(t *testing.T) {
	f, created, updated := versionedFlagFixture(t)

	if len(f.versions.versions) != 2 {
		t.Fatalf("versions = %+v, want one for the create and one for the update, none for the toggle", f.versions.versions)
	}
	first, second := f.versions.versions[0], f.versions.versions[1]
	wantFirst := domain.FlagSnapshot{Schema: domain.FlagSnapshotSchema, Name: "Dark mode", Description: new("Dark"), Rules: created.Rules, StartsAt: now}
	if first.FlagId != created.Id || first.Version != 1 || first.CreatedBy != 3 || !first.CreatedAt.Equal(now) || !reflect.DeepEqual(first.Snapshot, wantFirst) {
		t.Fatalf("first = %+v, want version 1 by user 3 with the created fields", first)
	}
	wantSecond := domain.FlagSnapshot{Schema: domain.FlagSnapshotSchema, Name: "Night mode", Rules: updated.Rules, StartsAt: updated.StartsAt, EndsAt: updated.EndsAt}
	if second.FlagId != created.Id || second.Version != 2 || second.CreatedBy != 6 || !second.CreatedAt.Equal(*updated.UpdatedAt) || !reflect.DeepEqual(second.Snapshot, wantSecond) {
		t.Fatalf("second = %+v, want version 2 by user 6 with the updated fields", second)
	}
}

func TestListFlagVersions(t *testing.T) {
	f, created, _ := versionedFlagFixture(t)
	ctx := context.Background()

	page, err := f.svc.ListVersions(ctx, domain.ListFlagVersionsQuery{EnvironmentId: 4, FlagId: created.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(page.Items) != 2 || page.Items[0].Version != 2 || page.Items[1].Version != 1 {
		t.Fatalf("items = %+v, want versions 2 and 1 of the flag", page.Items)
	}
	if _, err := f.svc.ListVersions(ctx, domain.ListFlagVersionsQuery{EnvironmentId: 5, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ListVersions in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestRestoreFlagVersion(t *testing.T) {
	f, created, _ := versionedFlagFixture(t)
	ctx := context.Background()
	command := domain.RestoreFlagVersionCommand{UserId: 7, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1}

	f.versions.versions[1].Snapshot.Schema = "v9"
	if _, err := f.svc.Restore(ctx, domain.RestoreFlagVersionCommand{UserId: 7, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 2}); err == nil || err.Error() != `unsupported flag snapshot schema "v9"` {
		t.Fatalf("Restore of an unknown schema err = %v, want it refused", err)
	}

	restored, err := f.svc.Restore(ctx, command)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.Version != 3 || restored.Name != "Dark mode" || *restored.Description != "Dark" || !restored.StartsAt.Equal(now) || restored.EndsAt != nil {
		t.Fatalf("restored = %+v, want version 3 with version 1's fields", restored)
	}
	if !reflect.DeepEqual(restored.Rules, created.Rules) {
		t.Fatalf("rules = %+v, want version 1's rules with their ids %+v", restored.Rules, created.Rules)
	}
	if !restored.Enabled || *restored.UpdatedBy != 7 || restored.Key != "dark" || restored.Type != domain.BOOLEAN {
		t.Fatalf("restored = %+v, want it still enabled, updated by user 7", restored)
	}
	if len(f.versions.versions) != 3 {
		t.Fatalf("versions = %+v, want a third", f.versions.versions)
	}
	if third := f.versions.versions[2]; third.Version != 3 || third.CreatedBy != 7 || !reflect.DeepEqual(third.Snapshot, f.versions.versions[0].Snapshot) {
		t.Fatalf("third = %+v, want version 3 by user 7 with version 1's snapshot", third)
	}
}

func TestRestoreFlagVersion_KeepsADescriptionOverTheCap(t *testing.T) {
	f, created, _ := versionedFlagFixture(t)
	long := strings.Repeat("x", maxDescriptionLength+1)
	f.versions.versions[0].Snapshot.Description = &long

	restored, err := f.svc.Restore(context.Background(), domain.RestoreFlagVersionCommand{UserId: 7, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1})
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored.Description == nil || *restored.Description != long {
		t.Fatalf("restored description = %v, want version 1's text kept", restored.Description)
	}
}

func TestRestoreFlagVersion_Rejected(t *testing.T) {
	tests := []struct {
		name  string
		setup func(f flagFixture, command *domain.RestoreFlagVersionCommand)
		want  error
	}{
		{"stale version", func(_ flagFixture, c *domain.RestoreFlagVersionCommand) { c.Version = 1 }, domain.ErrFlagChanged},
		{"changed during the restore", func(f flagFixture, _ *domain.RestoreFlagVersionCommand) { f.flags.updateErr = domain.ErrNotFound }, domain.ErrFlagChanged},
		{"version after the current one", func(_ flagFixture, c *domain.RestoreFlagVersionCommand) { c.RestoreVersion = 3 }, domain.ErrNotFound},
		{"version missing from the history", func(f flagFixture, _ *domain.RestoreFlagVersionCommand) {
			f.versions.versions = f.versions.versions[1:]
		}, domain.ErrNotFound},
		{"another environment", func(_ flagFixture, c *domain.RestoreFlagVersionCommand) { c.EnvironmentId = 5 }, domain.ErrNotFound},
		{"rule no longer valid", func(f flagFixture, _ *domain.RestoreFlagVersionCommand) {
			f.versions.versions[0].Snapshot.Rules[0].Expression = new("Rider.age >")
		}, domain.ErrInvalidRule},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, created, _ := versionedFlagFixture(t)
			command := domain.RestoreFlagVersionCommand{UserId: 7, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1}
			tt.setup(f, &command)
			versions := len(f.versions.versions)

			if _, err := f.svc.Restore(context.Background(), command); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if stored := f.flags.flags[created.Id]; stored.Version != 2 || stored.Name != "Night mode" {
				t.Fatalf("stored = %+v, want it unchanged at version 2", stored)
			}
			if len(f.versions.versions) != versions {
				t.Fatalf("versions = %+v, want no new one", f.versions.versions)
			}
		})
	}
}

func patchFlagCommand(flagId uint64, patch domain.FlagPatch) domain.PatchFlagCommand {
	return domain.PatchFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: flagId, Patch: patch}
}

func TestPatchFlag(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "true")
	command.Tags, command.Temporary = []string{"checkout"}, new(true)
	created, _ := f.svc.Create(ctx, command)

	enabled, err := f.svc.Patch(ctx, patchFlagCommand(created.Id, domain.FlagPatch{Enabled: new(true)}))
	if err != nil {
		t.Fatalf("Patch enabled: %v", err)
	}
	if !enabled.Enabled || !slices.Equal(enabled.Tags, []string{"checkout"}) || !enabled.Temporary || enabled.Version != 1 || *enabled.UpdatedBy != 6 {
		t.Fatalf("enabled = %+v, want it on by user 6 with its tags, mark and version kept", enabled)
	}
	tagged, err := f.svc.Patch(ctx, patchFlagCommand(created.Id, domain.FlagPatch{Tags: []string{"pricing", "beta-2", "checkout"}}))
	if err != nil {
		t.Fatalf("Patch tags: %v", err)
	}
	if !slices.Equal(tagged.Tags, []string{"beta-2", "checkout", "pricing"}) || !tagged.Enabled || !tagged.Temporary {
		t.Fatalf("tagged = %+v, want the tags sorted with enabled and the mark kept", tagged)
	}
	permanent, err := f.svc.Patch(ctx, patchFlagCommand(created.Id, domain.FlagPatch{Temporary: new(false), Tags: []string{}}))
	if err != nil {
		t.Fatalf("Patch temporary: %v", err)
	}
	if permanent.Temporary || permanent.Tags == nil || len(permanent.Tags) != 0 || !permanent.Enabled || permanent.Version != 1 {
		t.Fatalf("permanent = %+v, want it permanent with no tags, still on at version 1", permanent)
	}
	if len(f.versions.versions) != 1 {
		t.Fatalf("versions = %+v, want only the created one", f.versions.versions)
	}
}

func TestPatchFlag_Rejected(t *testing.T) {
	tests := []struct {
		name    string
		command func(created domain.Flag) domain.PatchFlagCommand
		want    error
	}{
		{"tag with uppercase", func(f domain.Flag) domain.PatchFlagCommand {
			return patchFlagCommand(f.Id, domain.FlagPatch{Tags: []string{"Checkout"}})
		}, domain.ErrInvalidInput},
		{"repeated tag", func(f domain.Flag) domain.PatchFlagCommand {
			return patchFlagCommand(f.Id, domain.FlagPatch{Tags: []string{"pricing", "pricing"}})
		}, domain.ErrInvalidInput},
		{"too many tags", func(f domain.Flag) domain.PatchFlagCommand {
			return patchFlagCommand(f.Id, domain.FlagPatch{Tags: numberedTags(maxFlagTags + 1)})
		}, domain.ErrInvalidInput},
		{"another environment", func(f domain.Flag) domain.PatchFlagCommand {
			c := patchFlagCommand(f.Id, domain.FlagPatch{Enabled: new(true)})
			c.EnvironmentId = 5
			return c
		}, domain.ErrNotFound},
		{"missing flag", func(f domain.Flag) domain.PatchFlagCommand {
			return patchFlagCommand(f.Id+1, domain.FlagPatch{Enabled: new(true)})
		}, domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

			if _, err := f.svc.Patch(context.Background(), tt.command(created)); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if stored := f.flags.flags[created.Id]; stored.Enabled || len(stored.Tags) != 0 || stored.UpdatedBy != nil {
				t.Fatalf("stored = %+v, want it unchanged", stored)
			}
		})
	}
}

func TestCheckPatch_DropsUnchangedFields(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "true")
	command.Tags, command.Temporary = []string{"checkout", "beta"}, new(true)
	tagged, _ := f.svc.Create(ctx, command)
	untagged, _ := f.svc.Create(ctx, createFlagCommand("plain", domain.BOOLEAN, "true"))

	tests := []struct {
		name  string
		flag  domain.Flag
		patch domain.FlagPatch
		want  domain.FlagPatch
	}{
		{"every field as stored", tagged, domain.FlagPatch{Enabled: new(false), Tags: []string{"checkout", "beta"}, Temporary: new(true)}, domain.FlagPatch{}},
		{"some fields changed", tagged, domain.FlagPatch{Enabled: new(true), Tags: []string{"pricing", "beta", "checkout"}, Temporary: new(true)},
			domain.FlagPatch{Enabled: new(true), Tags: []string{"beta", "checkout", "pricing"}}},
		{"tags cleared", tagged, domain.FlagPatch{Tags: []string{}}, domain.FlagPatch{Tags: []string{}}},
		{"no tags on an untagged flag", untagged, domain.FlagPatch{Tags: []string{}}, domain.FlagPatch{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored, patch, err := f.svc.CheckPatch(ctx, patchFlagCommand(tt.flag.Id, tt.patch))
			if err != nil || stored.Id != tt.flag.Id || !reflect.DeepEqual(patch, tt.want) {
				t.Fatalf("CheckPatch = %+v, %+v, %v, want flag %d with %+v", stored, patch, err, tt.flag.Id, tt.want)
			}
		})
	}
}

func numberedTags(count int) []string {
	tags := make([]string, 0, count)
	for i := range count {
		tags = append(tags, fmt.Sprintf("tag-%d", i))
	}
	return tags
}

func TestArchivedFlag_IsReadOnly(t *testing.T) {
	f, created, _ := versionedFlagFixture(t)
	ctx := context.Background()
	if _, err := f.svc.Patch(ctx, patchFlagCommand(created.Id, domain.FlagPatch{Enabled: new(false)})); err != nil {
		t.Fatalf("Patch: %v", err)
	}
	if _, err := f.svc.Archive(ctx, domain.ArchiveFlagsCommand{UserId: 6, EnvironmentId: 4, FlagIds: []uint64{created.Id}}); err != nil {
		t.Fatalf("Archive: %v", err)
	}

	if _, err := f.svc.Update(ctx, updateFlagCommand(created.Id, 2, "false")); !errors.Is(err, domain.ErrFlagArchived) {
		t.Fatalf("Update err = %v, want %v", err, domain.ErrFlagArchived)
	}
	restore := domain.RestoreFlagVersionCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1}
	if _, err := f.svc.Restore(ctx, restore); !errors.Is(err, domain.ErrFlagArchived) {
		t.Fatalf("Restore err = %v, want %v", err, domain.ErrFlagArchived)
	}
	for _, patch := range []domain.FlagPatch{{Enabled: new(true)}, {Tags: []string{"old"}}, {Temporary: new(false)}} {
		if _, err := f.svc.Patch(ctx, patchFlagCommand(created.Id, patch)); !errors.Is(err, domain.ErrFlagArchived) {
			t.Fatalf("Patch %+v err = %v, want %v", patch, err, domain.ErrFlagArchived)
		}
	}
	if stored := f.flags.flags[created.Id]; stored.Enabled || stored.Version != 2 || len(stored.Tags) != 0 || len(f.versions.versions) != 2 {
		t.Fatalf("stored = %+v, versions = %d, want it unchanged", stored, len(f.versions.versions))
	}

	if _, err := f.svc.Get(ctx, domain.GetFlagQuery{EnvironmentId: 4, FlagId: created.Id}); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if _, err := f.svc.Test(ctx, domain.TestFlagQuery{EnvironmentId: 4, FlagId: created.Id, Data: map[string]any{}}); err != nil {
		t.Fatalf("Test: %v", err)
	}
	if _, err := f.svc.ListVersions(ctx, domain.ListFlagVersionsQuery{EnvironmentId: 4, FlagId: created.Id, Page: domain.PageRequest{Limit: 50}}); err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if _, err := f.svc.Delete(ctx, domain.DeleteFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestArchiveFlags(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	first, _ := f.svc.Create(ctx, createFlagCommand("first", domain.BOOLEAN, "true"))
	second, _ := f.svc.Create(ctx, createFlagCommand("second", domain.BOOLEAN, "true"))
	archivedAt := now.Add(-time.Hour)
	stored := f.flags.flags[second.Id]
	stored.ArchivedAt = &archivedAt
	f.flags.flags[second.Id] = stored

	archived, err := f.svc.Archive(ctx, domain.ArchiveFlagsCommand{UserId: 6, EnvironmentId: 4, FlagIds: []uint64{second.Id, first.Id}})
	if err != nil || len(archived) != 1 || archived[0].Id != first.Id || archived[0].ArchivedAt == nil {
		t.Fatalf("Archive = %+v, %v, want only first, as archived", archived, err)
	}
	if got := f.flags.flags[first.Id]; got.ArchivedAt == nil || !got.ArchivedAt.Equal(now) || *got.UpdatedBy != 6 || got.Enabled {
		t.Fatalf("first = %+v, want it archived now by user 6 and still off", got)
	}
	if got := f.flags.flags[second.Id]; !got.ArchivedAt.Equal(archivedAt) {
		t.Fatalf("second = %+v, want it to keep its archived_at", got)
	}
}

func TestArchiveFlags_Rejected(t *testing.T) {
	tests := []struct {
		name    string
		flagIds func(off domain.Flag, on domain.Flag, other domain.Flag) []uint64
		want    error
		message string
	}{
		{"a flag that's on", func(off, on, _ domain.Flag) []uint64 { return []uint64{off.Id, on.Id} }, domain.ErrFlagEnabled,
			"flag on is on: turn it off before archiving it"},
		{"too many ids", func(_, _, _ domain.Flag) []uint64 { return make([]uint64, maxArchivedFlags+1) }, domain.ErrInvalidInput,
			"invalid input: flag_ids holds at most 100 ids"},
		{"repeated id", func(off, _, _ domain.Flag) []uint64 { return []uint64{off.Id, off.Id} }, domain.ErrInvalidInput,
			"invalid input: flag 1 is listed more than once"},
		{"unknown id", func(off, _, _ domain.Flag) []uint64 { return []uint64{off.Id, 99} }, domain.ErrInvalidInput,
			"invalid input: unknown flag 99"},
		{"flag in another environment", func(off, _, other domain.Flag) []uint64 { return []uint64{off.Id, other.Id} }, domain.ErrInvalidInput, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			ctx := context.Background()
			off, _ := f.svc.Create(ctx, createFlagCommand("off", domain.BOOLEAN, "true"))
			onCommand := createFlagCommand("on", domain.BOOLEAN, "true")
			onCommand.Enabled = true
			on, _ := f.svc.Create(ctx, onCommand)
			otherCommand := createFlagCommand("other", domain.BOOLEAN, "true")
			otherCommand.EnvironmentId = 5
			other, _ := f.svc.Create(ctx, otherCommand)

			_, err := f.svc.Archive(ctx, domain.ArchiveFlagsCommand{UserId: 6, EnvironmentId: 4, FlagIds: tt.flagIds(off, on, other)})
			if !errors.Is(err, tt.want) || (tt.message != "" && err.Error() != tt.message) {
				t.Fatalf("err = %v, want %v %q", err, tt.want, tt.message)
			}
			for _, flag := range f.flags.flags {
				if flag.ArchivedAt != nil {
					t.Fatalf("flag %s = %+v, want nothing archived", flag.Key, flag)
				}
			}
		})
	}
}

func TestUnarchiveFlags(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	first, _ := f.svc.Create(ctx, createFlagCommand("first", domain.BOOLEAN, "true"))
	second, _ := f.svc.Create(ctx, createFlagCommand("second", domain.BOOLEAN, "true"))
	if _, err := f.svc.Archive(ctx, domain.ArchiveFlagsCommand{UserId: 6, EnvironmentId: 4, FlagIds: []uint64{first.Id}}); err != nil {
		t.Fatalf("Archive: %v", err)
	}

	if _, err := f.svc.Unarchive(ctx, domain.UnarchiveFlagsCommand{UserId: 7, EnvironmentId: 4, FlagIds: []uint64{first.Id, first.Id}}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Unarchive with a repeated id err = %v, want %v", err, domain.ErrInvalidInput)
	}
	if _, err := f.svc.Unarchive(ctx, domain.UnarchiveFlagsCommand{UserId: 7, EnvironmentId: 5, FlagIds: []uint64{first.Id}}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Unarchive in another environment err = %v, want %v", err, domain.ErrInvalidInput)
	}
	if f.flags.flags[first.Id].ArchivedAt == nil {
		t.Fatalf("first = %+v, want it still archived", f.flags.flags[first.Id])
	}

	unarchived, err := f.svc.Unarchive(ctx, domain.UnarchiveFlagsCommand{UserId: 7, EnvironmentId: 4, FlagIds: []uint64{first.Id, second.Id}})
	if err != nil || len(unarchived) != 1 || unarchived[0].Id != first.Id || unarchived[0].ArchivedAt != nil {
		t.Fatalf("Unarchive = %+v, %v, want only first, as active", unarchived, err)
	}
	if got := f.flags.flags[first.Id]; got.ArchivedAt != nil || got.Enabled || *got.UpdatedBy != 7 {
		t.Fatalf("first = %+v, want it active, still off, by user 7", got)
	}
	if got := f.flags.flags[second.Id]; got.ArchivedAt != nil || got.UpdatedBy != nil {
		t.Fatalf("second = %+v, want it untouched", got)
	}
}

func TestListFlags(t *testing.T) {
	f := newFlagFixture()
	query := domain.ListFlagsQuery{EnvironmentId: 4, Filter: domain.FlagFilter{Search: "  Dark ", Tags: []string{"checkout"}, Archived: true}, Page: domain.PageRequest{Limit: 50}}

	if _, err := f.svc.List(context.Background(), query); err != nil {
		t.Fatalf("List: %v", err)
	}
	if want := (domain.FlagFilter{Search: "Dark", Tags: []string{"checkout"}, Archived: true}); !reflect.DeepEqual(f.flags.filter, want) {
		t.Fatalf("filter = %+v, want %+v", f.flags.filter, want)
	}
}

func TestListFlagTags(t *testing.T) {
	f := newFlagFixture()
	f.flags.tags = []string{"checkout", "pricing"}

	tags, err := f.svc.ListTags(context.Background(), domain.ListFlagTagsQuery{EnvironmentId: 4})
	if err != nil || !slices.Equal(tags, []string{"checkout", "pricing"}) {
		t.Fatalf("ListTags = %v, %v, want the repository's tags", tags, err)
	}
}

func TestTestFlag(t *testing.T) {
	rules := []domain.FlagRule{{Id: "r1", Expression: new("Rider.age > 20"), Value: `"blue"`}, {Id: "r2", Value: `"green"`}}
	matchedLast := domain.RuleEvaluation{RuleId: "r2", Rules: []domain.RuleResult{{Id: "r1", Err: domain.ErrInvalidData}, {Id: "r2", Matched: true}}}
	tests := []struct {
		name       string
		flag       func(*domain.Flag)
		evaluation domain.RuleEvaluation
		want       domain.FlagTestReason
		wantValue  *string
	}{
		{"matched", func(*domain.Flag) {}, matchedLast, domain.FlagTestMatched, new(`"green"`)},
		{"no match", func(*domain.Flag) {}, domain.RuleEvaluation{Rules: []domain.RuleResult{{Id: "r1"}}}, domain.FlagTestNoMatch, nil},
		{"disabled", func(flag *domain.Flag) { flag.Enabled = false }, matchedLast, domain.FlagTestDisabled, nil},
		{"not started", func(flag *domain.Flag) { flag.StartsAt = now.Add(time.Second) }, matchedLast, domain.FlagTestNotStarted, nil},
		{"starts now", func(flag *domain.Flag) { flag.StartsAt = now }, matchedLast, domain.FlagTestMatched, new(`"green"`)},
		{"ends now", func(flag *domain.Flag) { flag.EndsAt = new(now) }, matchedLast, domain.FlagTestEnded, nil},
		{"ends later", func(flag *domain.Flag) { flag.EndsAt = new(now.Add(time.Second)) }, matchedLast, domain.FlagTestMatched, new(`"green"`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			flag := domain.Flag{Id: 9, EnvironmentId: 4, Type: domain.STRING, Enabled: true, Rules: rules, StartsAt: now.Add(-time.Hour), Version: 3}
			tt.flag(&flag)
			f.flags.flags[flag.Id] = flag
			f.engine.evaluation = tt.evaluation
			data := map[string]any{"Rider": map[string]any{"age": 40}}

			test, err := f.svc.Test(context.Background(), domain.TestFlagQuery{EnvironmentId: 4, FlagId: 9, Data: data})
			if err != nil {
				t.Fatalf("Test: %v", err)
			}
			if test.Reason != tt.want || test.RuleId != tt.evaluation.RuleId || len(test.Rules) != len(tt.evaluation.Rules) {
				t.Fatalf("test = %+v, want reason %s and the engine's results", test, tt.want)
			}
			if (test.Value == nil) != (tt.wantValue == nil) || (test.Value != nil && *test.Value != *tt.wantValue) {
				t.Fatalf("value = %v, want %v", test.Value, tt.wantValue)
			}
			if input := f.engine.input; input == nil || !reflect.DeepEqual(input.Rules, rules) || input.Rollout != nil || input.Data["Rider"] == nil {
				t.Fatalf("engine got %+v, want the flag's rules, no rollout and the data", f.engine.input)
			}
		})
	}
}

func TestTestFlag_NotFound(t *testing.T) {
	f := newFlagFixture()
	f.flags.flags[9] = domain.Flag{Id: 9, EnvironmentId: 4, Enabled: true, StartsAt: now, Version: 1}
	if _, err := f.svc.Test(context.Background(), domain.TestFlagQuery{EnvironmentId: 5, FlagId: 9, Data: map[string]any{}}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Test in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if f.engine.input != nil {
		t.Fatalf("engine evaluated %+v, want nothing for a missing flag", f.engine.input)
	}
}

func TestDeleteFlag(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	if _, err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 5, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
	deleted, err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id})
	if err != nil || deleted.Id != created.Id || deleted.Key != "dark" {
		t.Fatalf("Delete = %+v, %v, want the deleted flag", deleted, err)
	}
	if !f.flags.flags[created.Id].IsDeleted {
		t.Fatalf("flag = %+v, want deleted", f.flags.flags[created.Id])
	}
	if _, err := f.svc.Get(context.Background(), domain.GetFlagQuery{EnvironmentId: 4, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if _, err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
}

func percentageRollout(percentage float64) *domain.FlagRollout {
	return &domain.FlagRollout{Type: domain.PERCENTAGE, Config: percentageConfig(percentage)}
}

func TestCreateFlag_Rollout(t *testing.T) {
	f := newFlagFixture()
	command := createFlagCommand("dark", domain.BOOLEAN, "true")
	command.ProjectId, command.Rollout = 5, percentageRollout(25)

	created, err := f.svc.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !reflect.DeepEqual(created.Rollout, percentageRollout(25)) || !reflect.DeepEqual(f.flags.flags[created.Id].Rollout, percentageRollout(25)) {
		t.Fatalf("rollout = %+v, want the 25%% rollout saved", created.Rollout)
	}
	if !reflect.DeepEqual(f.versions.versions[0].Snapshot.Rollout, percentageRollout(25)) {
		t.Fatalf("snapshot rollout = %+v, want the rollout in version 1", f.versions.versions[0].Snapshot.Rollout)
	}
}

func TestCreateFlag_RolloutRejected(t *testing.T) {
	starts := now
	tests := []struct {
		name    string
		rollout *domain.FlagRollout
		want    string
	}{
		{"gradual without a start", &domain.FlagRollout{Type: domain.GRADUAL, Config: gradualConfig(domain.RolloutStep{Percentage: 10})}, "rollout: invalid input: starts_at is required for a GRADUAL rollout"},
		{"percentage with a start", &domain.FlagRollout{Type: domain.PERCENTAGE, Config: percentageConfig(5), StartsAt: &starts}, "rollout: invalid input: starts_at is only for a GRADUAL rollout"},
		{"not an identifier", &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.city", Percentage: new(5.0)}}, "rollout: invalid input: config.attribute Rider.city isn't one of the project's identifier attributes"},
		{"bad percentage", percentageRollout(-5), "rollout: config.percentage: invalid input: percentage must be from 0 to 100 with at most two decimals"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			command := createFlagCommand("dark", domain.BOOLEAN, "true")
			command.ProjectId, command.Rollout = 5, tt.rollout
			if _, err := f.svc.Create(context.Background(), command); !errors.Is(err, domain.ErrInvalidInput) || err.Error() != tt.want {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
			if len(f.flags.flags) != 0 || len(f.versions.versions) != 0 {
				t.Fatalf("saved %d flags and %d versions, want none", len(f.flags.flags), len(f.versions.versions))
			}
		})
	}
}

func TestUpdateFlag_Rollout(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "true")
	command.ProjectId, command.Rollout = 5, percentageRollout(25)
	created, _ := f.svc.Create(ctx, command)

	unmarked := f.attributes.attributes[1]
	unmarked.Identifier = false
	f.attributes.attributes[1] = unmarked

	update := updateFlagCommand(created.Id, 1, "true")
	update.ProjectId, update.Rollout = 5, percentageRollout(50)
	updated, err := f.svc.Update(ctx, update)
	if err != nil {
		t.Fatalf("Update keeping an unmarked attribute: %v", err)
	}
	if !reflect.DeepEqual(updated.Rollout, percentageRollout(50)) || !reflect.DeepEqual(f.versions.versions[1].Snapshot.Rollout, percentageRollout(50)) {
		t.Fatalf("rollout = %+v, want 50%% saved and in version 2", updated.Rollout)
	}

	changed := updateFlagCommand(created.Id, 2, "true")
	changed.ProjectId = 5
	changed.Rollout = &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.city", Percentage: new(5.0)}}
	if _, err := f.svc.Update(ctx, changed); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Update to a non-identifier err = %v, want %v", err, domain.ErrInvalidInput)
	}

	cleared := updateFlagCommand(created.Id, 2, "true")
	cleared.ProjectId = 5
	updated, err = f.svc.Update(ctx, cleared)
	if err != nil || updated.Rollout != nil || f.versions.versions[2].Snapshot.Rollout != nil {
		t.Fatalf("Update without a rollout = %+v, %v, want the rollout cleared", updated.Rollout, err)
	}
}

func TestRestoreFlagVersion_Rollout(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "true")
	command.ProjectId, command.Rollout = 5, percentageRollout(25)
	created, _ := f.svc.Create(ctx, command)
	update := updateFlagCommand(created.Id, 1, "true")
	update.ProjectId = 5
	if _, err := f.svc.Update(ctx, update); err != nil {
		t.Fatalf("Update: %v", err)
	}

	restored, err := f.svc.Restore(ctx, domain.RestoreFlagVersionCommand{UserId: 6, ProjectId: 5, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1})
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !reflect.DeepEqual(restored.Rollout, percentageRollout(25)) || restored.Version != 3 {
		t.Fatalf("restored = %+v at version %d, want version 1's rollout as version 3", restored.Rollout, restored.Version)
	}
}

func TestTestFlag_Rollout(t *testing.T) {
	rules := []domain.FlagRule{{Id: "r1", Value: `"green"`}}
	matched := domain.RuleEvaluation{RuleId: "r1", Rules: []domain.RuleResult{{Id: "r1", Matched: true}}}
	starts := now.Add(-90 * time.Minute)
	gradual := &domain.FlagRollout{Type: domain.GRADUAL, StartsAt: &starts,
		Config: gradualConfig(domain.RolloutStep{AfterMinutes: 0, Percentage: 10}, domain.RolloutStep{AfterMinutes: 60, Percentage: 30}, domain.RolloutStep{AfterMinutes: 120, Percentage: 100})}
	tests := []struct {
		name           string
		rollout        *domain.FlagRollout
		enabled        bool
		evaluation     domain.RolloutEvaluation
		want           domain.FlagTestReason
		wantPercentage float64
	}{
		{"in the rollout", percentageRollout(25), true, domain.RolloutEvaluation{Bucket: 12.34, Included: true}, domain.FlagTestMatched, 25},
		{"outside the rollout", percentageRollout(25), true, domain.RolloutEvaluation{Bucket: 80}, domain.FlagTestNotInRollout, 25},
		{"no identifier", percentageRollout(25), true, domain.RolloutEvaluation{Err: domain.ErrInvalidData}, domain.FlagTestNotInRollout, 25},
		{"current gradual step", gradual, true, domain.RolloutEvaluation{Bucket: 20, Included: true}, domain.FlagTestMatched, 30},
		{"off comes first", percentageRollout(25), false, domain.RolloutEvaluation{Bucket: 80}, domain.FlagTestDisabled, 25},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlagFixture()
			f.flags.flags[9] = domain.Flag{Id: 9, EnvironmentId: 4, Key: "dark", Type: domain.STRING, Enabled: tt.enabled, Rules: rules, Rollout: tt.rollout, StartsAt: now.Add(-time.Hour), Version: 3}
			f.engine.evaluation, f.engine.rollout = matched, tt.evaluation

			test, err := f.svc.Test(context.Background(), domain.TestFlagQuery{EnvironmentId: 4, FlagId: 9, Data: map[string]any{}})
			if err != nil {
				t.Fatalf("Test: %v", err)
			}
			if test.Reason != tt.want || test.RuleId != "r1" || len(test.Rules) != 1 {
				t.Fatalf("test = %+v, want reason %s with the rules still evaluated", test, tt.want)
			}
			if (test.Value != nil) != (tt.want == domain.FlagTestMatched) {
				t.Fatalf("value = %v, want one only when matched", test.Value)
			}
			rollout := test.Rollout
			if rollout == nil || rollout.Percentage != tt.wantPercentage || !reflect.DeepEqual(rollout.Evaluation, tt.evaluation) {
				t.Fatalf("rollout = %+v, want %v%% with the engine's evaluation %+v", rollout, tt.wantPercentage, tt.evaluation)
			}
			if want := (domain.RolloutInput{Seed: "dark", Attribute: "Rider.id", Percentage: tt.wantPercentage}); f.engine.input.Rollout == nil || *f.engine.input.Rollout != want {
				t.Fatalf("engine rolled out %+v, want %+v: the flag key, the attribute and the current percentage", f.engine.input.Rollout, want)
			}
		})
	}
}

func TestTestFlag_NoRollout(t *testing.T) {
	f := newFlagFixture()
	f.flags.flags[9] = domain.Flag{Id: 9, EnvironmentId: 4, Key: "dark", Enabled: true, StartsAt: now, Version: 1}
	test, err := f.svc.Test(context.Background(), domain.TestFlagQuery{EnvironmentId: 4, FlagId: 9, Data: map[string]any{}})
	if err != nil || test.Rollout != nil || f.engine.input.Rollout != nil {
		t.Fatalf("test = %+v, %v, engine rolled out %+v, want no rollout", test, err, f.engine.input.Rollout)
	}
}

func gradualRollout(startsAt time.Time, steps ...domain.RolloutStep) *domain.FlagRollout {
	return &domain.FlagRollout{Type: domain.GRADUAL, Config: gradualConfig(steps...), StartsAt: &startsAt}
}

var rampSteps = []domain.RolloutStep{{Percentage: 10}, {AfterMinutes: 1440, Percentage: 50}}

func newPromotionFixture() flagFixture {
	f := newFlagFixture()
	earlier := now.Add(-48 * time.Hour)
	f.flags.flags = map[uint64]domain.Flag{
		1: {Id: 1, EnvironmentId: 6, Key: "checkout", Name: "New checkout", Description: new("Staging copy"), Type: domain.BOOLEAN,
			Tags: []string{"pricing"}, Rules: []domain.FlagRule{{Id: "r1", Expression: new("Rider.age > 20"), Value: "true"}, {Id: "r2", Value: "false"}},
			Rollout: gradualRollout(earlier, rampSteps...), StartsAt: earlier, Version: 4, CreatedBy: 3, CreatedAt: earlier},
		2: {Id: 2, EnvironmentId: 6, Key: "tips", Name: "Tip presets", Type: domain.JSON, Tags: []string{}, Temporary: true,
			Rules: []domain.FlagRule{{Id: "r3", Value: "[20,50,100]"}}, StartsAt: earlier, Version: 1, CreatedBy: 3, CreatedAt: earlier},
		3: {Id: 3, EnvironmentId: 4, Key: "checkout", Name: "Checkout", Type: domain.BOOLEAN, Enabled: true, Tags: []string{"web"}, Temporary: true,
			Rules: []domain.FlagRule{{Id: "p1", Value: "true"}}, StartsAt: now.Add(-time.Hour), Version: 2, CreatedBy: 3, CreatedAt: now.Add(-time.Hour)},
	}
	f.flags.nextId = 3
	return f
}

func promoteCommand() domain.PromoteFlagsCommand {
	return domain.PromoteFlagsCommand{
		UserId:              7,
		Access:              domain.Access{ProjectId: 5, ProjectKey: "checkout", Owner: true},
		EnvironmentId:       4,
		SourceEnvironmentId: 6,
		Flags:               []domain.FlagPromotion{{Key: "checkout", Version: 4, TargetVersion: new(uint64(2))}, {Key: "tips", Version: 1}},
	}
}

func TestPromoteFlags(t *testing.T) {
	f := newPromotionFixture()
	staging := []domain.Flag{f.flags.flags[1], f.flags.flags[2]}

	promoted, err := f.svc.Promote(context.Background(), promoteCommand())
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	checkout, tips := f.flags.flags[3], f.flags.flags[4]
	if len(promoted) != 2 || !reflect.DeepEqual(promoted[0], checkout) || !reflect.DeepEqual(promoted[1], tips) {
		t.Fatalf("promoted = %+v, want production's checkout and tips in request order", promoted)
	}
	if checkout.Version != 3 || !checkout.Enabled || checkout.Name != "New checkout" || *checkout.Description != "Staging copy" ||
		!reflect.DeepEqual(checkout.Rules, staging[0].Rules) || !reflect.DeepEqual(checkout.Rollout, gradualRollout(now, rampSteps...)) ||
		!checkout.StartsAt.Equal(now.Add(-time.Hour)) || !slices.Equal(checkout.Tags, []string{"pricing"}) || checkout.Temporary {
		t.Fatalf("production checkout = %+v, want staging's fields and rule ids at version 3, still on, keeping its past start, with the ramp starting now", checkout)
	}
	if tips.EnvironmentId != 4 || tips.Enabled || tips.Version != 1 || tips.Type != domain.JSON || tips.CreatedBy != 7 ||
		!reflect.DeepEqual(tips.Rules, staging[1].Rules) || !tips.Temporary || !slices.Equal(tips.Tags, []string{}) || !tips.StartsAt.Equal(staging[1].StartsAt) {
		t.Fatalf("production tips = %+v, want a copy of staging's tips, created off at version 1", tips)
	}
	if !reflect.DeepEqual(f.flags.flags[1], staging[0]) || !reflect.DeepEqual(f.flags.flags[2], staging[1]) {
		t.Fatalf("staging flags = %+v, want them unchanged", []domain.Flag{f.flags.flags[1], f.flags.flags[2]})
	}
	versions := f.versions.versions
	if len(versions) != 2 || versions[0].FlagId != 3 || versions[0].Version != 3 || versions[0].CreatedBy != 7 ||
		versions[1].FlagId != 4 || versions[1].Version != 1 || versions[1].CreatedBy != 7 {
		t.Fatalf("versions = %+v, want checkout's version 3 and tips' version 1 by user 7", versions)
	}
}

func TestPromoteFlags_OneLookupAndOneWriteOfEachKind(t *testing.T) {
	f := newPromotionFixture()
	f.segments = segmentsOf(
		domain.Segment{Id: 1, ProjectId: 5, Key: "beta-riders", Expression: `Rider.beta == true`, Version: 1},
		domain.Segment{Id: 2, ProjectId: 5, Key: "staff", Expression: `Rider.staff == true`, Version: 1},
	)
	f.svc.segments = f.segments
	checkout, tips := f.flags.flags[1], f.flags.flags[2]
	checkout.Rules = []domain.FlagRule{{Id: "r1", Expression: new(`in segment "staff" or in segment "beta-riders"`), Value: "true"}, {Id: "r2", Value: "false"}}
	tips.Rules, tips.Rollout = []domain.FlagRule{{Id: "r3", Expression: new(`in segment "staff"`), Value: "[20,50,100]"}}, percentageRollout(25)
	f.flags.flags[1], f.flags.flags[2] = checkout, tips

	promoted, err := f.svc.Promote(context.Background(), promoteCommand())
	if err != nil || len(promoted) != 2 {
		t.Fatalf("Promote = %+v, %v, want both flags", promoted, err)
	}
	if !reflect.DeepEqual(f.segments.keyLookups, [][]string{{"beta-riders", "staff"}}) {
		t.Fatalf("segment lookups = %v, want one for both flags' keys", f.segments.keyLookups)
	}
	if f.attributes.projectLoads != 1 || f.attributes.pathLookups != 0 {
		t.Fatalf("attributes loaded %d times and looked up %d times, want one load for both rollouts", f.attributes.projectLoads, f.attributes.pathLookups)
	}
	if f.flags.createdMany != 1 || f.flags.updatedPromoted != 1 || f.versions.creates != 1 {
		t.Fatalf("%d creates, %d updates and %d version writes, want one of each", f.flags.createdMany, f.flags.updatedPromoted, f.versions.creates)
	}
	if production := f.flags.flags[3]; !slices.Equal(production.SegmentKeys, []string{"beta-riders", "staff"}) || !slices.Equal(production.Tags, []string{"pricing"}) {
		t.Fatalf("production checkout = %+v, want staging's segments and tags in the one update", production)
	}

	f = newPromotionFixture()
	command := promoteCommand()
	command.Flags = command.Flags[1:]
	if _, err := f.svc.Promote(context.Background(), command); err != nil || f.attributes.projectLoads != 0 || f.segments.keyLookups != nil || f.flags.updatedPromoted != 1 {
		t.Fatalf("Promote without rollouts or segments = %v, %d attribute loads, segment lookups %v, want no lookups", err, f.attributes.projectLoads, f.segments.keyLookups)
	}
}

func TestPromoteFlags_TargetChangedMeanwhile(t *testing.T) {
	f := newPromotionFixture()
	f.flags.stale = []uint64{3}
	if _, err := f.svc.Promote(context.Background(), promoteCommand()); !errors.Is(err, domain.ErrFlagChanged) || !strings.HasPrefix(err.Error(), "checkout: ") {
		t.Fatalf("Promote err = %v, want checkout named as changed", err)
	}
	if len(f.versions.versions) != 0 {
		t.Fatalf("versions = %+v, want none saved", f.versions.versions)
	}
}

func TestPromoteFlags_CopiesADescriptionOverTheCap(t *testing.T) {
	f := newPromotionFixture()
	long := strings.Repeat("x", maxDescriptionLength+1)
	source := f.flags.flags[1]
	source.Description = &long
	f.flags.flags[1] = source

	if _, err := f.svc.Promote(context.Background(), promoteCommand()); err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if promoted := f.flags.flags[3].Description; promoted == nil || *promoted != long {
		t.Fatalf("promoted description = %v, want staging's text copied", promoted)
	}
}

func TestPromoteFlags_RampStart(t *testing.T) {
	started := now.Add(-time.Hour)
	otherSteps := []domain.RolloutStep{{Percentage: 5}, {AfterMinutes: 60, Percentage: 50}}
	tests := []struct {
		name   string
		source *domain.FlagRollout
		target *domain.FlagRollout
		want   *domain.FlagRollout
	}{
		{"a new ramp starts now", gradualRollout(now.Add(-48*time.Hour), rampSteps...), nil, gradualRollout(now, rampSteps...)},
		{"the same ramp keeps its start", gradualRollout(now.Add(-48*time.Hour), rampSteps...), gradualRollout(started, rampSteps...), gradualRollout(started, rampSteps...)},
		{"a changed ramp starts now", gradualRollout(now.Add(-48*time.Hour), rampSteps...), gradualRollout(started, otherSteps...), gradualRollout(now, rampSteps...)},
		{"a percentage is copied as it is", percentageRollout(25), gradualRollout(started, rampSteps...), percentageRollout(25)},
		{"no rollout clears it", nil, percentageRollout(25), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPromotionFixture()
			source, target := f.flags.flags[1], f.flags.flags[3]
			source.Rollout, target.Rollout = tt.source, tt.target
			f.flags.flags[1], f.flags.flags[3] = source, target
			command := promoteCommand()
			command.Flags = command.Flags[:1]

			if _, err := f.svc.Promote(context.Background(), command); err != nil {
				t.Fatalf("Promote: %v", err)
			}
			if got := f.flags.flags[3].Rollout; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("rollout = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestPromoteFlags_Start(t *testing.T) {
	earlier, later, future := now.Add(-48*time.Hour), now.Add(-time.Hour), now.Add(time.Hour)
	tests := []struct {
		name   string
		source time.Time
		ends   *time.Time
		target time.Time
		want   time.Time
	}{
		{"both past keeps the target's", earlier, nil, later, later},
		{"a past start later in the source keeps the target's", later, nil, earlier, earlier},
		{"a future source start is copied", future, nil, later, future},
		{"a future target start takes the source's", earlier, nil, future, earlier},
		{"a source ending before the target's start is copied whole", earlier, new(now.Add(-2 * time.Hour)), later, earlier},
		{"a source ending after the target's start keeps it", earlier, new(future), later, later},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPromotionFixture()
			source, target := f.flags.flags[1], f.flags.flags[3]
			source.StartsAt, source.EndsAt, target.StartsAt = tt.source, tt.ends, tt.target
			f.flags.flags[1], f.flags.flags[3] = source, target
			command := promoteCommand()
			command.Flags = command.Flags[:1]

			if _, err := f.svc.Promote(context.Background(), command); err != nil {
				t.Fatalf("Promote: %v", err)
			}
			if got := f.flags.flags[3].StartsAt; !got.Equal(tt.want) {
				t.Fatalf("starts_at = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPromoteFlags_Rejected(t *testing.T) {
	readOnlyProduction := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{
		document(statement(domain.ALLOW, domain.FlagUpdate, "project/checkout/environment/production"), statement(domain.ALLOW, domain.FlagCreate, "project/checkout/environment/production"))}}
	noCreate := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{
		document(statement(domain.ALLOW, domain.EnvironmentRead, "project/checkout"), statement(domain.ALLOW, domain.FlagUpdate, "project/checkout/environment/production"))}}
	tooMany := make([]domain.FlagPromotion, 0, maxPromotedFlags+1)
	for i := range maxPromotedFlags + 1 {
		tooMany = append(tooMany, domain.FlagPromotion{Key: fmt.Sprintf("flag-%d", i), Version: 1})
	}
	tests := []struct {
		name    string
		setup   func(f flagFixture, command *domain.PromoteFlagsCommand)
		want    error
		message string
	}{
		{"same environment", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.SourceEnvironmentId = 4 }, domain.ErrInvalidInput, "invalid input: source_environment_id must be another environment"},
		{"unknown environment", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.SourceEnvironmentId = 99 }, domain.ErrInvalidInput, "invalid input: unknown environment 99"},
		{"too many flags", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Flags = tooMany }, domain.ErrInvalidInput, "invalid input: flags holds at most 100 flags"},
		{"repeated key", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Flags = append(c.Flags, c.Flags[0]) }, domain.ErrInvalidInput, "invalid input: flag checkout is listed more than once"},
		{"unknown key", func(_ flagFixture, c *domain.PromoteFlagsCommand) {
			c.Flags = append(c.Flags, domain.FlagPromotion{Key: "ghost", Version: 1})
		}, domain.ErrInvalidInput, "invalid input: unknown flag ghost"},
		{"source archived", func(f flagFixture, _ *domain.PromoteFlagsCommand) {
			flag := f.flags.flags[2]
			flag.ArchivedAt = new(now)
			f.flags.flags[2] = flag
		}, domain.ErrFlagArchived, "tips: flag is archived"},
		{"stale source", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Flags[1].Version = 2 }, domain.ErrFlagChanged, "tips: flag was changed since you read it"},
		{"target already has the key", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Flags[0].TargetVersion = nil }, domain.ErrFlagKeyTaken, "checkout: a flag with this key already exists in the environment"},
		{"target missing", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Flags[1].TargetVersion = new(uint64(1)) }, domain.ErrFlagChanged, "tips: flag was changed since you read it"},
		{"stale target", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Flags[0].TargetVersion = new(uint64(1)) }, domain.ErrFlagChanged, "checkout: flag was changed since you read it"},
		{"target archived", func(f flagFixture, _ *domain.PromoteFlagsCommand) {
			flag := f.flags.flags[3]
			flag.ArchivedAt = new(now)
			f.flags.flags[3] = flag
		}, domain.ErrFlagArchived, "checkout: flag is archived"},
		{"type differs", func(f flagFixture, _ *domain.PromoteFlagsCommand) {
			flag := f.flags.flags[3]
			flag.Type, flag.Rules = domain.STRING, []domain.FlagRule{{Id: "p1", Value: `"on"`}}
			f.flags.flags[3] = flag
		}, domain.ErrFlagTypeDiffers, "checkout: the flag has another type in the target environment"},
		{"source not readable", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Access = readOnlyProduction }, domain.ErrForbidden, "permission denied: environment:read"},
		{"creating without flag:create", func(_ flagFixture, c *domain.PromoteFlagsCommand) { c.Access = noCreate }, domain.ErrForbidden, "permission denied: flag:create"},
		{"rollout attribute no longer an identifier", func(f flagFixture, _ *domain.PromoteFlagsCommand) {
			flag := f.flags.flags[2]
			flag.Rollout = &domain.FlagRollout{Type: domain.PERCENTAGE, Config: domain.RolloutConfig{Schema: "v1", Attribute: "Rider.city", Percentage: new(25.0)}}
			f.flags.flags[2] = flag
		}, domain.ErrInvalidInput, "tips: rollout: invalid input: config.attribute Rider.city isn't one of the project's identifier attributes"},
		{"invalid rule", func(f flagFixture, _ *domain.PromoteFlagsCommand) {
			flag := f.flags.flags[2]
			flag.Rules = []domain.FlagRule{{Id: "r3", Expression: new("Rider.age >"), Value: "[1]"}}
			f.flags.flags[2] = flag
		}, domain.ErrInvalidRule, "tips: rule 1: invalid rule"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPromotionFixture()
			command := promoteCommand()
			tt.setup(f, &command)
			before := maps.Clone(f.flags.flags)

			_, err := f.svc.Promote(context.Background(), command)
			if !errors.Is(err, tt.want) || err.Error() != tt.message {
				t.Fatalf("err = %v, want %q", err, tt.message)
			}
			if !maps.EqualFunc(before, f.flags.flags, func(a, b domain.Flag) bool { return reflect.DeepEqual(a, b) }) || len(f.versions.versions) != 0 {
				t.Fatalf("flags = %+v and versions = %+v, want nothing written", f.flags.flags, f.versions.versions)
			}
		})
	}
}

func TestCompareFlags(t *testing.T) {
	f := newPromotionFixture()
	query := domain.CompareFlagsQuery{Access: promoteCommand().Access, EnvironmentId: 4, SourceEnvironmentId: 6, Differs: true, Page: domain.PageRequest{Limit: 50}}

	page, err := f.svc.Compare(context.Background(), query)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	target := f.flags.flags[3]
	want := []domain.FlagComparison{{Source: f.flags.flags[1], Target: &target}, {Source: f.flags.flags[2]}}
	if !reflect.DeepEqual(page.Items, want) || page.NextCursor != nil {
		t.Fatalf("page = %+v, want staging's checkout beside production's and tips with no target", page)
	}
	if !reflect.DeepEqual(f.flags.compared, []any{uint64(6), uint64(4), true, now}) {
		t.Fatalf("compared %v, want staging against production with differs at the service's now", f.flags.compared)
	}
}

func TestCompareFlags_Rejected(t *testing.T) {
	denied := domain.Access{ProjectId: 5, ProjectKey: "checkout", Documents: []domain.PolicyDocument{
		document(statement(domain.ALLOW, domain.EnvironmentRead, "project/checkout/environment/production"))}}
	owner := promoteCommand().Access
	tests := []struct {
		name  string
		query domain.CompareFlagsQuery
		want  error
	}{
		{"same environment", domain.CompareFlagsQuery{Access: owner, EnvironmentId: 4, SourceEnvironmentId: 4}, domain.ErrInvalidInput},
		{"unknown environment", domain.CompareFlagsQuery{Access: owner, EnvironmentId: 4, SourceEnvironmentId: 99}, domain.ErrInvalidInput},
		{"source not readable", domain.CompareFlagsQuery{Access: denied, EnvironmentId: 4, SourceEnvironmentId: 6}, domain.ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPromotionFixture()
			tt.query.Page = domain.PageRequest{Limit: 50}
			if _, err := f.svc.Compare(context.Background(), tt.query); !errors.Is(err, tt.want) || f.flags.compared != nil {
				t.Fatalf("err = %v and compared %v, want %v before any lookup", err, f.flags.compared, tt.want)
			}
		})
	}
}

func TestFlagSegments_CheckedOnSave(t *testing.T) {
	ctx := context.Background()
	known, unknown := new(`in segment "beta-riders" and Rider.age > 20`), new(`Rider.age > 20 or in segment "vip"`)
	f := newFlagFixture()

	command := createFlagCommand("dark", domain.BOOLEAN, "")
	command.ProjectId = 5
	command.Rules = []domain.FlagRule{{Expression: known, Value: "true"}, {Expression: unknown, Value: "true"}, {Value: "false"}}
	if _, err := f.svc.Create(ctx, command); !errors.Is(err, domain.ErrInvalidInput) || err.Error() != `rule 2: invalid input: unknown segment "vip"` {
		t.Fatalf("Create err = %v, want rule 2 naming the unknown segment", err)
	}
	command.ProjectId = 6
	command.Rules = []domain.FlagRule{{Expression: known, Value: "true"}}
	if _, err := f.svc.Create(ctx, command); err == nil || err.Error() != `rule 1: invalid input: unknown segment "beta-riders"` {
		t.Fatalf("Create in another project err = %v, want the segment unknown there", err)
	}
	command.ProjectId = 5
	created, err := f.svc.Create(ctx, command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	update := updateFlagCommand(created.Id, 1, "true")
	update.ProjectId = 5
	update.Rules = []domain.FlagRule{{Id: created.Rules[0].Id, Expression: unknown, Value: "true"}}
	if _, err := f.svc.Update(ctx, update); err == nil || err.Error() != `rule 1: invalid input: unknown segment "vip"` {
		t.Fatalf("Update err = %v, want the unknown segment refused", err)
	}
	update.Rules = []domain.FlagRule{{Value: "true"}}
	if _, err := f.svc.Update(ctx, update); err != nil {
		t.Fatalf("Update: %v", err)
	}

	f.segments.segments[1] = domain.Segment{Id: 1, ProjectId: 5, Key: "beta-riders", IsDeleted: true}
	restore := domain.RestoreFlagVersionCommand{UserId: 7, ProjectId: 5, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1}
	if _, err := f.svc.Restore(ctx, restore); err == nil || err.Error() != `rule 1: invalid input: unknown segment "beta-riders"` {
		t.Fatalf("Restore err = %v, want a version naming a deleted segment refused", err)
	}
}

func TestFlagReferences_RecordedOnSave(t *testing.T) {
	ctx := context.Background()
	f := newFlagFixture()
	f.segments = segmentsOf(
		domain.Segment{Id: 1, ProjectId: 5, Key: "beta-riders", Expression: `Rider.beta == true`, Version: 1},
		domain.Segment{Id: 2, ProjectId: 5, Key: "staff", Expression: `Rider.staff == true`, Version: 1},
	)
	f.svc.segments = f.segments
	city, staff := `Rider.city == "BLR" and in segment "staff"`, `in segment "staff" or in segment "beta-riders" or Rider.city == "DEL"`
	f.engine.attributes = map[string][]domain.RuleAttribute{
		city:  {{Path: "Rider.city", Type: domain.AttributeString}},
		staff: {{Path: "Rider.city", Type: domain.AttributeString}},
	}
	command := createFlagCommand("dark", domain.BOOLEAN, "")
	command.ProjectId, command.Rollout = 5, percentageRollout(25)
	command.Rules = []domain.FlagRule{{Expression: new("  " + city + " "), Value: "true"}, {Expression: &staff, Value: "true"}, {Value: "false"}}
	created, err := f.svc.Create(ctx, command)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	wantSegments, wantAttributes := []string{"beta-riders", "staff"}, []string{"Rider.city", "Rider.id"}
	if stored := f.flags.flags[created.Id]; !slices.Equal(stored.SegmentKeys, wantSegments) || !slices.Equal(stored.AttributePaths, wantAttributes) {
		t.Fatalf("references = %v and %v, want %v and %v: each once, sorted, with the rollout's attribute", stored.SegmentKeys, stored.AttributePaths, wantSegments, wantAttributes)
	}

	update := updateFlagCommand(created.Id, 1, "true")
	update.ProjectId = 5
	updated, err := f.svc.Update(ctx, update)
	if err != nil || updated.SegmentKeys == nil || len(updated.SegmentKeys) != 0 || updated.AttributePaths == nil || len(updated.AttributePaths) != 0 {
		t.Fatalf("Update without targeting or rollout = %+v, %v, want empty references", updated, err)
	}

	restored, err := f.svc.Restore(ctx, domain.RestoreFlagVersionCommand{UserId: 7, ProjectId: 5, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1})
	if err != nil || !slices.Equal(restored.SegmentKeys, wantSegments) || !slices.Equal(restored.AttributePaths, wantAttributes) {
		t.Fatalf("Restore = %+v, %v, want version 1's references back", restored, err)
	}
}

func TestPromoteFlags_UnknownSegment(t *testing.T) {
	f := newPromotionFixture()
	checkout := f.flags.flags[1]
	checkout.Rules = []domain.FlagRule{{Id: "r1", Expression: new(`in segment "vip"`), Value: "true"}}
	f.flags.flags[1] = checkout
	if _, err := f.svc.Promote(context.Background(), promoteCommand()); err == nil || err.Error() != `checkout: rule 1: invalid input: unknown segment "vip"` {
		t.Fatalf("Promote err = %v, want the flag key and rule naming the unknown segment", err)
	}
	if f.flags.flags[3].Version != 2 || len(f.flags.flags) != 3 {
		t.Fatalf("flags = %+v, want nothing promoted", f.flags.flags)
	}
}

func TestTestFlag_Segments(t *testing.T) {
	f := newFlagFixture()
	f.segments = segmentsOf(
		domain.Segment{Id: 1, ProjectId: 5, Key: "beta-riders", Expression: `Rider.beta == true`, Version: 2},
		domain.Segment{Id: 2, ProjectId: 5, Key: "staff", Expression: `Rider.staff == true`, Version: 1},
		domain.Segment{Id: 3, ProjectId: 6, Key: "vip", Expression: `Rider.vip == true`, Version: 1},
	)
	f.svc.segments = f.segments
	rules := []domain.FlagRule{
		{Id: "r1", Expression: new(`in segment "beta-riders" and not(in segment "vip")`), Value: "true"},
		{Id: "r2", Expression: new(`Rider.age >`), Value: "true"},
		{Id: "r3", Expression: new(`in segment "beta-riders"`), Value: "false"},
	}
	f.flags.flags[9] = domain.Flag{Id: 9, EnvironmentId: 4, Type: domain.BOOLEAN, Enabled: true, Rules: rules, StartsAt: now, Version: 3}

	if _, err := f.svc.Test(context.Background(), domain.TestFlagQuery{ProjectId: 5, EnvironmentId: 4, FlagId: 9, Data: map[string]any{}}); err != nil {
		t.Fatalf("Test: %v", err)
	}
	if segments := f.engine.input.Segments; len(segments) != 1 || segments[0].Id != 1 || segments[0].Key != "beta-riders" {
		t.Fatalf("engine got segments %+v, want the project's beta-riders only", segments)
	}

	f.flags.flags[9] = domain.Flag{Id: 9, EnvironmentId: 4, Type: domain.BOOLEAN, Enabled: true, Rules: []domain.FlagRule{{Id: "r1", Value: "true"}}, StartsAt: now, Version: 3}
	if _, err := f.svc.Test(context.Background(), domain.TestFlagQuery{ProjectId: 5, EnvironmentId: 4, FlagId: 9, Data: map[string]any{}}); err != nil || f.engine.input.Segments != nil {
		t.Fatalf("Test = %v with segments %+v, want none loaded for rules without references", err, f.engine.input.Segments)
	}
}
