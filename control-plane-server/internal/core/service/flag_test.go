package service

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeFlags struct {
	flags               map[uint64]domain.Flag
	searched            []uint64
	nextId              uint64
	updateErr           error
	deletedEnvironments []uint64
	deletedProjects     []uint64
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

func (f *fakeFlags) FindByEnvironment(context.Context, uint64, domain.PageRequest) (domain.Page[domain.Flag], error) {
	return domain.Page[domain.Flag]{}, nil
}

func (f *fakeFlags) FindById(_ context.Context, environmentId uint64, id uint64) (domain.Flag, error) {
	stored, ok := f.flags[id]
	if !ok || stored.IsDeleted || stored.EnvironmentId != environmentId {
		return domain.Flag{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeFlags) FindByRuleText(_ context.Context, environmentIds []uint64, text string, page domain.PageRequest) (domain.Page[domain.Flag], error) {
	f.searched = environmentIds
	result := domain.Page[domain.Flag]{Items: []domain.Flag{}}
	for _, id := range slices.Sorted(maps.Keys(f.flags)) {
		flag := f.flags[id]
		if flag.IsDeleted || id <= page.Cursor || !slices.Contains(environmentIds, flag.EnvironmentId) {
			continue
		}
		if !slices.ContainsFunc(flag.Rules, func(rule domain.FlagRule) bool {
			return rule.Expression != nil && strings.Contains(*rule.Expression, text)
		}) {
			continue
		}
		if len(result.Items) == page.Limit {
			cursor := result.Items[page.Limit-1].Id
			result.NextCursor = &cursor
			break
		}
		result.Items = append(result.Items, flag)
	}
	return result, nil
}

func (f *fakeFlags) Update(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	if f.updateErr != nil {
		return domain.Flag{}, f.updateErr
	}
	stored, err := f.FindById(ctx, flag.EnvironmentId, flag.Id)
	if err != nil || stored.Version != flag.Version {
		return domain.Flag{}, domain.ErrNotFound
	}
	stored.Name, stored.Description, stored.Rules = flag.Name, flag.Description, flag.Rules
	stored.StartsAt, stored.EndsAt, stored.UpdatedBy = flag.StartsAt, flag.EndsAt, flag.UpdatedBy
	stored.UpdatedAt = new(now.Add(time.Minute))
	stored.Version++
	f.flags[stored.Id] = stored
	return stored, nil
}

func (f *fakeFlags) Toggle(ctx context.Context, environmentId uint64, id uint64, enabled bool, updatedBy uint64) (domain.Flag, error) {
	stored, err := f.FindById(ctx, environmentId, id)
	if err != nil {
		return domain.Flag{}, err
	}
	stored.Enabled, stored.UpdatedBy = enabled, &updatedBy
	f.flags[id] = stored
	return stored, nil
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

func (f *fakeFlags) DeleteByProject(_ context.Context, projectId uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectId)
	return nil
}

type fakeFlagVersions struct {
	versions []domain.FlagVersion
}

func (f *fakeFlagVersions) Create(_ context.Context, version domain.FlagVersion) error {
	for _, stored := range f.versions {
		if stored.FlagId == version.FlagId && stored.Version == version.Version {
			return errors.New("duplicate flag version")
		}
	}
	f.versions = append(f.versions, version)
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
	validated  []string
	attributes map[string][]domain.RuleAttribute
	evaluation domain.RuleEvaluation
	evaluated  []domain.FlagRule
	version    uint64
	data       map[string]any
}

func (f *fakeEngine) Evaluate(_ context.Context, _ string, _ map[string]any) (bool, error) {
	return false, nil
}

func (f *fakeEngine) EvaluateRules(_ context.Context, rules []domain.FlagRule, version uint64, data map[string]any) domain.RuleEvaluation {
	f.evaluated, f.version, f.data = rules, version, data
	return f.evaluation
}

func (f *fakeEngine) Validate(_ context.Context, rule string) error {
	f.validated = append(f.validated, rule)
	if strings.HasSuffix(rule, ">") {
		return domain.ErrInvalidRule
	}
	return nil
}

func (f *fakeEngine) Attributes(_ context.Context, rule string) ([]domain.RuleAttribute, error) {
	if strings.HasSuffix(rule, ">") {
		return nil, domain.ErrInvalidRule
	}
	return f.attributes[rule], nil
}

type flagFixture struct {
	svc      *FlagDomainService
	flags    *fakeFlags
	versions *fakeFlagVersions
	engine   *fakeEngine
}

func newFlagFixture() flagFixture {
	f := flagFixture{flags: &fakeFlags{flags: map[uint64]domain.Flag{}}, versions: &fakeFlagVersions{}, engine: &fakeEngine{}}
	f.svc = NewFlagDomainService(f.flags, f.versions, f.engine)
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
			if flag.Version != 1 || !flag.StartsAt.Equal(now) || len(f.engine.validated) != 0 {
				t.Fatalf("flag = %+v, validated = %v, want version 1 starting now with nothing validated", flag, f.engine.validated)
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
	if len(f.engine.validated) != 2 || f.engine.validated[0] != `Rider.city == "Bangalore"` {
		t.Fatalf("validated = %v, want the two trimmed expressions", f.engine.validated)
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
	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); err != nil {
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

func TestFlagVersions_SavedOnCreateAndUpdate(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "")
	command.Description = new("Dark")
	command.Rules = []domain.FlagRule{{Expression: new("Rider.age > 20"), Value: "true"}, {Value: "false"}}
	created, _ := f.svc.Create(ctx, command)

	update := updateFlagCommand(created.Id, 1, "false")
	update.StartsAt, update.EndsAt = now.Add(time.Hour), new(now.Add(2*time.Hour))
	updated, err := f.svc.Update(ctx, update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := f.svc.Toggle(ctx, domain.ToggleFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id, Enabled: true}); err != nil {
		t.Fatalf("Toggle: %v", err)
	}

	if len(f.versions.versions) != 2 {
		t.Fatalf("versions = %+v, want one for the create and one for the update, none for the toggle", f.versions.versions)
	}
	first, second := f.versions.versions[0], f.versions.versions[1]
	wantFirst := domain.FlagSnapshot{Schema: domain.FlagSnapshotSchema, Name: "Dark mode", Description: new("Dark"), Rules: created.Rules, StartsAt: now}
	if first.FlagId != created.Id || first.Version != 1 || first.CreatedBy != 3 || !first.CreatedAt.Equal(now) || !reflect.DeepEqual(first.Snapshot, wantFirst) {
		t.Fatalf("first = %+v, want version 1 by user 3 with the created fields", first)
	}
	wantSecond := domain.FlagSnapshot{Schema: domain.FlagSnapshotSchema, Name: "Night mode", Rules: updated.Rules, StartsAt: update.StartsAt, EndsAt: update.EndsAt}
	if second.FlagId != created.Id || second.Version != 2 || second.CreatedBy != 6 || !second.CreatedAt.Equal(*updated.UpdatedAt) || !reflect.DeepEqual(second.Snapshot, wantSecond) {
		t.Fatalf("second = %+v, want version 2 by user 6 with the updated fields", second)
	}
}

func TestListFlagVersions(t *testing.T) {
	f := newFlagFixture()
	ctx := context.Background()
	created, _ := f.svc.Create(ctx, createFlagCommand("dark", domain.BOOLEAN, "true"))
	other, _ := f.svc.Create(ctx, createFlagCommand("other", domain.BOOLEAN, "true"))
	if _, err := f.svc.Update(ctx, updateFlagCommand(created.Id, 1, "false")); err != nil {
		t.Fatalf("Update: %v", err)
	}

	page, err := f.svc.ListVersions(ctx, domain.ListFlagVersionsQuery{EnvironmentId: 4, FlagId: created.Id, Page: domain.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(page.Items) != 2 || page.Items[0].Version != 2 || page.Items[1].Version != 1 {
		t.Fatalf("items = %+v, want versions 2 and 1 of the flag", page.Items)
	}
	if _, err := f.svc.ListVersions(ctx, domain.ListFlagVersionsQuery{EnvironmentId: 5, FlagId: other.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ListVersions in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
}

func restoreFixture(t *testing.T) (flagFixture, domain.Flag) {
	t.Helper()
	f := newFlagFixture()
	ctx := context.Background()
	command := createFlagCommand("dark", domain.BOOLEAN, "")
	command.Description = new("Dark")
	command.Rules = []domain.FlagRule{{Expression: new("Rider.age > 20"), Value: "true"}, {Value: "false"}}
	created, _ := f.svc.Create(ctx, command)
	if _, err := f.svc.Toggle(ctx, domain.ToggleFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id, Enabled: true}); err != nil {
		t.Fatalf("Toggle: %v", err)
	}
	update := updateFlagCommand(created.Id, 1, "true")
	update.StartsAt, update.EndsAt = now.Add(time.Hour), new(now.Add(2*time.Hour))
	if _, err := f.svc.Update(ctx, update); err != nil {
		t.Fatalf("Update: %v", err)
	}
	return f, created
}

func TestRestoreFlagVersion(t *testing.T) {
	f, created := restoreFixture(t)

	command := domain.RestoreFlagVersionCommand{UserId: 7, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1}
	restored, err := f.svc.Restore(context.Background(), command)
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

func TestRestoreFlagVersion_Rejected(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(f flagFixture, command *domain.RestoreFlagVersionCommand)
		want    error
		wantMsg string
	}{
		{"stale version", func(_ flagFixture, c *domain.RestoreFlagVersionCommand) { c.Version = 1 }, domain.ErrFlagChanged, ""},
		{"changed during the restore", func(f flagFixture, _ *domain.RestoreFlagVersionCommand) { f.flags.updateErr = domain.ErrNotFound }, domain.ErrFlagChanged, ""},
		{"missing version", func(_ flagFixture, c *domain.RestoreFlagVersionCommand) { c.RestoreVersion = 9 }, domain.ErrNotFound, ""},
		{"another environment", func(_ flagFixture, c *domain.RestoreFlagVersionCommand) { c.EnvironmentId = 5 }, domain.ErrNotFound, ""},
		{"rule no longer valid", func(f flagFixture, _ *domain.RestoreFlagVersionCommand) {
			f.versions.versions[0].Snapshot.Rules[0].Expression = new("Rider.age >")
		}, domain.ErrInvalidRule, ""},
		{"unknown snapshot schema", func(f flagFixture, _ *domain.RestoreFlagVersionCommand) {
			f.versions.versions[0].Snapshot.Schema = "v9"
		}, nil, `unsupported flag snapshot schema "v9"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, created := restoreFixture(t)
			f.versions.versions[0].Snapshot.Rules = slices.Clone(f.versions.versions[0].Snapshot.Rules)
			command := domain.RestoreFlagVersionCommand{UserId: 7, EnvironmentId: 4, FlagId: created.Id, Version: 2, RestoreVersion: 1}
			tt.setup(f, &command)

			_, err := f.svc.Restore(context.Background(), command)
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.wantMsg != "" && (err == nil || err.Error() != tt.wantMsg) {
				t.Fatalf("err = %v, want %q", err, tt.wantMsg)
			}
			if stored := f.flags.flags[created.Id]; stored.Version != 2 || stored.Name != "Night mode" {
				t.Fatalf("stored = %+v, want it unchanged at version 2", stored)
			}
			if len(f.versions.versions) != 2 {
				t.Fatalf("versions = %+v, want no new one", f.versions.versions)
			}
		})
	}
}

func TestToggleFlag(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	toggled, err := f.svc.Toggle(context.Background(), domain.ToggleFlagCommand{UserId: 6, EnvironmentId: 4, FlagId: created.Id, Enabled: true})
	if err != nil {
		t.Fatalf("Toggle: %v", err)
	}
	if !toggled.Enabled || toggled.Version != 1 || *toggled.UpdatedBy != 6 {
		t.Fatalf("toggled = %+v, want enabled by user 6 at version 1", toggled)
	}
	if _, err := f.svc.Toggle(context.Background(), domain.ToggleFlagCommand{UserId: 6, EnvironmentId: 5, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Toggle in another environment err = %v, want %v", err, domain.ErrNotFound)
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
			if len(f.engine.evaluated) != len(rules) || f.engine.version != 3 || f.engine.data["Rider"] == nil {
				t.Fatalf("engine got rules %+v, version %d and data %v, want the flag's rules, version and the data", f.engine.evaluated, f.engine.version, f.engine.data)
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
	if f.engine.evaluated != nil {
		t.Fatalf("engine evaluated %+v, want nothing for a missing flag", f.engine.evaluated)
	}
}

func TestDeleteFlag(t *testing.T) {
	f := newFlagFixture()
	created, _ := f.svc.Create(context.Background(), createFlagCommand("dark", domain.BOOLEAN, "true"))

	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 5, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete in another environment err = %v, want %v", err, domain.ErrNotFound)
	}
	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !f.flags.flags[created.Id].IsDeleted {
		t.Fatalf("flag = %+v, want deleted", f.flags.flags[created.Id])
	}
	if _, err := f.svc.Get(context.Background(), domain.GetFlagQuery{EnvironmentId: 4, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get after Delete err = %v, want %v", err, domain.ErrNotFound)
	}
	if err := f.svc.Delete(context.Background(), domain.DeleteFlagCommand{UserId: 3, EnvironmentId: 4, FlagId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
}
