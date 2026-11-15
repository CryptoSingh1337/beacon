package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

type fakeRolloutStrategies struct {
	strategies      map[uint64]domain.RolloutStrategy
	nextId          uint64
	deletedProjects []uint64
}

func (f *fakeRolloutStrategies) Create(_ context.Context, strategy domain.RolloutStrategy) (domain.RolloutStrategy, error) {
	f.nextId++
	strategy.Id = f.nextId
	f.strategies[strategy.Id] = strategy
	return strategy, nil
}

func (f *fakeRolloutStrategies) FindPageByProject(_ context.Context, projectId uint64, _ domain.PageRequest) (domain.Page[domain.RolloutStrategy], error) {
	page := domain.Page[domain.RolloutStrategy]{Items: []domain.RolloutStrategy{}}
	for id := uint64(1); id <= f.nextId; id++ {
		if stored, ok := f.strategies[id]; ok && !stored.IsDeleted && stored.ProjectId == projectId {
			page.Items = append(page.Items, stored)
		}
	}
	return page, nil
}

func (f *fakeRolloutStrategies) FindById(_ context.Context, projectId uint64, id uint64) (domain.RolloutStrategy, error) {
	stored, ok := f.strategies[id]
	if !ok || stored.IsDeleted || stored.ProjectId != projectId {
		return domain.RolloutStrategy{}, domain.ErrNotFound
	}
	return stored, nil
}

func (f *fakeRolloutStrategies) Update(ctx context.Context, strategy domain.RolloutStrategy) (domain.RolloutStrategy, error) {
	stored, err := f.FindById(ctx, strategy.ProjectId, strategy.Id)
	if err != nil || stored.Version != strategy.Version {
		return domain.RolloutStrategy{}, domain.ErrNotFound
	}
	stored.Name, stored.Description, stored.Type, stored.Config = strategy.Name, strategy.Description, strategy.Type, strategy.Config
	stored.UpdatedBy = strategy.UpdatedBy
	stored.Version++
	f.strategies[stored.Id] = stored
	return stored, nil
}

func (f *fakeRolloutStrategies) Delete(ctx context.Context, projectId uint64, id uint64, deletedBy uint64) (domain.RolloutStrategy, error) {
	stored, err := f.FindById(ctx, projectId, id)
	if err != nil {
		return domain.RolloutStrategy{}, err
	}
	stored.IsDeleted, stored.UpdatedBy = true, &deletedBy
	f.strategies[id] = stored
	return stored, nil
}

func (f *fakeRolloutStrategies) DeleteByProjects(_ context.Context, projectIds []uint64, _ uint64) error {
	f.deletedProjects = append(f.deletedProjects, projectIds...)
	return nil
}

func identifierAttributes() *fakeContextAttributes {
	return &fakeContextAttributes{nextId: 3, attributes: map[uint64]domain.ContextAttribute{
		1: {Id: 1, ProjectId: 5, Path: "Rider.id", Type: domain.AttributeString, Identifier: true, Version: 1},
		2: {Id: 2, ProjectId: 5, Path: "Rider.city", Type: domain.AttributeString, Version: 1},
		3: {Id: 3, ProjectId: 5, Path: "Driver.id", Type: domain.AttributeNumber, Identifier: true, Version: 1},
	}}
}

func percentageConfig(percentage float64) domain.RolloutConfig {
	return domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: &percentage}
}

func gradualConfig(steps ...domain.RolloutStep) domain.RolloutConfig {
	return domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Steps: steps}
}

type rolloutStrategyFixture struct {
	svc        *RolloutStrategyDomainService
	strategies *fakeRolloutStrategies
	attributes *fakeContextAttributes
}

func newRolloutStrategyFixture() rolloutStrategyFixture {
	f := rolloutStrategyFixture{strategies: &fakeRolloutStrategies{strategies: map[uint64]domain.RolloutStrategy{}}, attributes: identifierAttributes()}
	f.svc = NewRolloutStrategyDomainService(f.strategies, f.attributes)
	f.svc.now = func() time.Time { return now }
	return f
}

func TestValidateRolloutConfig(t *testing.T) {
	tests := []struct {
		name        string
		rolloutType domain.RolloutStrategyType
		config      domain.RolloutConfig
		want        string
	}{
		{"percentage", domain.PERCENTAGE, percentageConfig(25), ""},
		{"zero percent", domain.PERCENTAGE, percentageConfig(0), ""},
		{"two decimals", domain.PERCENTAGE, percentageConfig(0.29), ""},
		{"full", domain.PERCENTAGE, percentageConfig(100), ""},
		{"number identifier", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v1", Attribute: "Driver.id", Percentage: new(5.0)}, ""},
		{"gradual", domain.GRADUAL, gradualConfig(domain.RolloutStep{AfterMinutes: 0, Percentage: 10}, domain.RolloutStep{AfterMinutes: 2880, Percentage: 100}), ""},
		{"unknown type", "CANARY", percentageConfig(25), "invalid input: type must be PERCENTAGE or GRADUAL"},
		{"no type", "", percentageConfig(25), "invalid input: type must be PERCENTAGE or GRADUAL"},
		{"wrong schema", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v2", Attribute: "Rider.id", Percentage: new(25.0)}, `invalid input: config.schema must be "v1"`},
		{"percentage without percentage", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id"}, "invalid input: a PERCENTAGE rollout has config.percentage and no config.steps"},
		{"percentage with steps", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: new(25.0), Steps: []domain.RolloutStep{{Percentage: 10}}}, "invalid input: a PERCENTAGE rollout has config.percentage and no config.steps"},
		{"negative", domain.PERCENTAGE, percentageConfig(-1), "config.percentage: invalid input: percentage must be from 0 to 100 with at most two decimals"},
		{"over 100", domain.PERCENTAGE, percentageConfig(100.01), "config.percentage: invalid input: percentage must be from 0 to 100 with at most two decimals"},
		{"three decimals", domain.PERCENTAGE, percentageConfig(12.345), "config.percentage: invalid input: percentage must be from 0 to 100 with at most two decimals"},
		{"gradual without steps", domain.GRADUAL, gradualConfig(), "invalid input: a GRADUAL rollout has config.steps and no config.percentage"},
		{"gradual with percentage", domain.GRADUAL, domain.RolloutConfig{Schema: "v1", Attribute: "Rider.id", Percentage: new(5.0), Steps: []domain.RolloutStep{{Percentage: 10}}}, "invalid input: a GRADUAL rollout has config.steps and no config.percentage"},
		{"too many steps", domain.GRADUAL, gradualConfig(make([]domain.RolloutStep, 21)...), "invalid input: a rollout has at most 20 steps"},
		{"step after a year", domain.GRADUAL, gradualConfig(domain.RolloutStep{AfterMinutes: 525601, Percentage: 10}), "step 1: invalid input: after_minutes is at most 525600, a year"},
		{"step percentage", domain.GRADUAL, gradualConfig(domain.RolloutStep{Percentage: 10}, domain.RolloutStep{AfterMinutes: 60, Percentage: 101}), "step 2: invalid input: percentage must be from 0 to 100 with at most two decimals"},
		{"steps out of order", domain.GRADUAL, gradualConfig(domain.RolloutStep{AfterMinutes: 60, Percentage: 10}, domain.RolloutStep{AfterMinutes: 60, Percentage: 20}), "step 2: invalid input: after_minutes must be later than the step before"},
		{"steps going down", domain.GRADUAL, gradualConfig(domain.RolloutStep{AfterMinutes: 0, Percentage: 50}, domain.RolloutStep{AfterMinutes: 60, Percentage: 50}), "step 2: invalid input: percentage must be higher than the step before"},
		{"no attribute", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v1", Percentage: new(25.0)}, "invalid input: config.attribute is required"},
		{"undeclared attribute", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v1", Attribute: "Rider.email", Percentage: new(25.0)}, "invalid input: config.attribute Rider.email isn't one of the project's identifier attributes"},
		{"not an identifier", domain.PERCENTAGE, domain.RolloutConfig{Schema: "v1", Attribute: "Rider.city", Percentage: new(25.0)}, "invalid input: config.attribute Rider.city isn't one of the project's identifier attributes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRolloutConfig(context.Background(), identifierAttributes(), 5, tt.rolloutType, tt.config, "")
			if tt.want == "" {
				if err != nil {
					t.Fatalf("err = %v, want none", err)
				}
				return
			}
			if !errors.Is(err, domain.ErrInvalidInput) || err.Error() != tt.want {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestValidateRolloutConfig_AttributeOfAnotherProject(t *testing.T) {
	err := validateRolloutConfig(context.Background(), identifierAttributes(), 6, domain.PERCENTAGE, percentageConfig(25), "")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v, want %v for an identifier of another project", err, domain.ErrInvalidInput)
	}
}

func TestValidateRolloutConfig_KeepsAnUnchangedAttribute(t *testing.T) {
	attributes := identifierAttributes()
	unmarked := attributes.attributes[1]
	unmarked.Identifier = false
	attributes.attributes[1] = unmarked

	if err := validateRolloutConfig(context.Background(), attributes, 5, domain.PERCENTAGE, percentageConfig(25), "Rider.id"); err != nil {
		t.Fatalf("unchanged attribute err = %v, want none", err)
	}
	if err := validateRolloutConfig(context.Background(), attributes, 5, domain.PERCENTAGE, percentageConfig(25), "Driver.id"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("changed to an unmarked attribute err = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestRolloutPercentage(t *testing.T) {
	starts := now.Add(-time.Hour)
	steps := []domain.RolloutStep{{AfterMinutes: 30, Percentage: 10}, {AfterMinutes: 60, Percentage: 25}, {AfterMinutes: 120, Percentage: 100}}
	gradual := domain.FlagRollout{Type: domain.GRADUAL, Config: gradualConfig(steps...), StartsAt: &starts}
	tests := []struct {
		name string
		at   time.Time
		want float64
	}{
		{"before the start", starts.Add(-time.Minute), 0},
		{"before the first step", starts.Add(29 * time.Minute), 0},
		{"at the first step", starts.Add(30 * time.Minute), 10},
		{"between steps", starts.Add(59 * time.Minute), 10},
		{"at the second step", starts.Add(60 * time.Minute), 25},
		{"after the last step", starts.Add(48 * time.Hour), 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rolloutPercentage(gradual, tt.at); got != tt.want {
				t.Fatalf("percentage = %v, want %v", got, tt.want)
			}
		})
	}
	if got := rolloutPercentage(domain.FlagRollout{Type: domain.PERCENTAGE, Config: percentageConfig(42.5)}, now); got != 42.5 {
		t.Fatalf("PERCENTAGE = %v, want 42.5", got)
	}
}

func TestRolloutStrategies(t *testing.T) {
	f := newRolloutStrategyFixture()
	ctx := context.Background()

	created, err := f.svc.Create(ctx, domain.CreateRolloutStrategyCommand{UserId: 3, ProjectId: 5, Name: "  Weekly ramp ", Type: domain.GRADUAL,
		Config: gradualConfig(domain.RolloutStep{Percentage: 10}, domain.RolloutStep{AfterMinutes: 10080, Percentage: 100})})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Id == 0 || created.Name != "Weekly ramp" || created.ProjectId != 5 || created.Version != 1 || created.CreatedBy != 3 || !created.CreatedAt.Equal(now) {
		t.Fatalf("created = %+v, want the trimmed name at version 1", created)
	}

	if _, err := f.svc.Update(ctx, domain.UpdateRolloutStrategyCommand{UserId: 4, ProjectId: 5, StrategyId: created.Id, Version: 2, Name: "x", Type: domain.PERCENTAGE, Config: percentageConfig(5)}); !errors.Is(err, domain.ErrRolloutStrategyChanged) {
		t.Fatalf("stale Update err = %v, want %v", err, domain.ErrRolloutStrategyChanged)
	}
	updated, err := f.svc.Update(ctx, domain.UpdateRolloutStrategyCommand{UserId: 4, ProjectId: 5, StrategyId: created.Id, Version: 1, Name: "Five percent", Type: domain.PERCENTAGE, Config: percentageConfig(5)})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Version != 2 || updated.Name != "Five percent" || updated.Type != domain.PERCENTAGE || !reflect.DeepEqual(updated.Config, percentageConfig(5)) || *updated.UpdatedBy != 4 {
		t.Fatalf("updated = %+v, want the new fields at version 2", updated)
	}
	if _, err := f.svc.Update(ctx, domain.UpdateRolloutStrategyCommand{UserId: 4, ProjectId: 6, StrategyId: created.Id, Version: 2, Name: "x", Type: domain.PERCENTAGE, Config: percentageConfig(5)}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update in another project err = %v, want %v", err, domain.ErrNotFound)
	}

	page, err := f.svc.List(ctx, domain.ListRolloutStrategiesQuery{ProjectId: 5})
	if err != nil || len(page.Items) != 1 || page.Items[0].Id != created.Id {
		t.Fatalf("List = %+v, %v, want the one strategy", page, err)
	}

	deleted, err := f.svc.Delete(ctx, domain.DeleteRolloutStrategyCommand{UserId: 4, ProjectId: 5, StrategyId: created.Id})
	if err != nil || deleted.Id != created.Id || deleted.Name != "Five percent" {
		t.Fatalf("Delete = %+v, %v, want the deleted strategy", deleted, err)
	}
	if _, err := f.svc.Delete(ctx, domain.DeleteRolloutStrategyCommand{UserId: 4, ProjectId: 5, StrategyId: created.Id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second Delete err = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestRolloutStrategies_Rejected(t *testing.T) {
	f := newRolloutStrategyFixture()
	ctx := context.Background()
	tests := []struct {
		name    string
		command domain.CreateRolloutStrategyCommand
	}{
		{"blank name", domain.CreateRolloutStrategyCommand{ProjectId: 5, Name: " ", Type: domain.PERCENTAGE, Config: percentageConfig(5)}},
		{"bad config", domain.CreateRolloutStrategyCommand{ProjectId: 5, Name: "x", Type: domain.PERCENTAGE, Config: percentageConfig(500)}},
		{"no identifier", domain.CreateRolloutStrategyCommand{ProjectId: 7, Name: "x", Type: domain.PERCENTAGE, Config: percentageConfig(5)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.svc.Create(ctx, tt.command); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("err = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
	if len(f.strategies.strategies) != 0 {
		t.Fatalf("strategies = %+v, want none saved", f.strategies.strategies)
	}
}
