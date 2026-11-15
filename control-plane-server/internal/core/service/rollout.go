package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

const (
	maxRolloutSteps        = 20
	maxRolloutStepMinutes  = 365 * 24 * 60
	rolloutPercentageScale = 100
)

var rolloutTypes = []domain.RolloutStrategyType{domain.PERCENTAGE, domain.GRADUAL}

type attributeFinder interface {
	FindByPath(ctx context.Context, projectId uint64, path string) (domain.ContextAttribute, error)
}

type loadedAttributes map[string]domain.ContextAttribute

func (a loadedAttributes) FindByPath(_ context.Context, _ uint64, path string) (domain.ContextAttribute, error) {
	attribute, ok := a[path]
	if !ok {
		return domain.ContextAttribute{}, domain.ErrNotFound
	}
	return attribute, nil
}

func validateRolloutConfig(ctx context.Context, attributes attributeFinder, projectId uint64, rolloutType domain.RolloutStrategyType, config domain.RolloutConfig, storedAttribute string) error {
	if !slices.Contains(rolloutTypes, rolloutType) {
		return fmt.Errorf("%w: type must be PERCENTAGE or GRADUAL", domain.ErrInvalidInput)
	}
	if config.Schema != domain.RolloutConfigSchema {
		return fmt.Errorf("%w: config.schema must be %q", domain.ErrInvalidInput, domain.RolloutConfigSchema)
	}
	switch rolloutType {
	case domain.PERCENTAGE:
		if config.Percentage == nil || len(config.Steps) > 0 {
			return fmt.Errorf("%w: a PERCENTAGE rollout has config.percentage and no config.steps", domain.ErrInvalidInput)
		}
		if err := validateRolloutPercentage(*config.Percentage); err != nil {
			return fmt.Errorf("config.percentage: %w", err)
		}
	case domain.GRADUAL:
		if config.Percentage != nil || len(config.Steps) == 0 {
			return fmt.Errorf("%w: a GRADUAL rollout has config.steps and no config.percentage", domain.ErrInvalidInput)
		}
		if err := validateRolloutSteps(config.Steps); err != nil {
			return err
		}
	}
	if config.Attribute == "" {
		return fmt.Errorf("%w: config.attribute is required", domain.ErrInvalidInput)
	}
	if config.Attribute == storedAttribute {
		return nil
	}
	attribute, err := attributes.FindByPath(ctx, projectId, config.Attribute)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !attribute.Identifier) {
		return fmt.Errorf("%w: config.attribute %s isn't one of the project's identifier attributes", domain.ErrInvalidInput, config.Attribute)
	}
	return err
}

func validateRolloutSteps(steps []domain.RolloutStep) error {
	if len(steps) > maxRolloutSteps {
		return fmt.Errorf("%w: a rollout has at most %d steps", domain.ErrInvalidInput, maxRolloutSteps)
	}
	for i, step := range steps {
		if step.AfterMinutes > maxRolloutStepMinutes {
			return fmt.Errorf("step %d: %w: after_minutes is at most %d, a year", i+1, domain.ErrInvalidInput, maxRolloutStepMinutes)
		}
		if err := validateRolloutPercentage(step.Percentage); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
		if i == 0 {
			continue
		}
		if step.AfterMinutes <= steps[i-1].AfterMinutes {
			return fmt.Errorf("step %d: %w: after_minutes must be later than the step before", i+1, domain.ErrInvalidInput)
		}
		if step.Percentage <= steps[i-1].Percentage {
			return fmt.Errorf("step %d: %w: percentage must be higher than the step before", i+1, domain.ErrInvalidInput)
		}
	}
	return nil
}

func validateRolloutPercentage(percentage float64) error {
	scaled := percentage * rolloutPercentageScale
	if percentage < 0 || percentage > 100 || math.Abs(scaled-math.Round(scaled)) > 1e-9 {
		return fmt.Errorf("%w: percentage must be from 0 to 100 with at most two decimals", domain.ErrInvalidInput)
	}
	return nil
}

func validateFlagRollout(ctx context.Context, attributes attributeFinder, projectId uint64, rollout *domain.FlagRollout, stored *domain.FlagRollout) error {
	if rollout == nil {
		return nil
	}
	storedAttribute := ""
	if stored != nil {
		storedAttribute = stored.Config.Attribute
	}
	if err := validateRolloutConfig(ctx, attributes, projectId, rollout.Type, rollout.Config, storedAttribute); err != nil {
		return fmt.Errorf("rollout: %w", err)
	}
	if rollout.Type == domain.GRADUAL && rollout.StartsAt == nil {
		return fmt.Errorf("rollout: %w: starts_at is required for a GRADUAL rollout", domain.ErrInvalidInput)
	}
	if rollout.Type == domain.PERCENTAGE && rollout.StartsAt != nil {
		return fmt.Errorf("rollout: %w: starts_at is only for a GRADUAL rollout", domain.ErrInvalidInput)
	}
	return nil
}

func approvedRollout(rollout *domain.FlagRollout, stored *domain.FlagRollout, now time.Time) *domain.FlagRollout {
	if rollout == nil || rollout.Type != domain.GRADUAL || rollout.StartsAt == nil || !rollout.StartsAt.Before(now) {
		return rollout
	}
	if stored != nil && stored.StartsAt != nil && stored.StartsAt.Equal(*rollout.StartsAt) {
		return rollout
	}
	approved := *rollout
	approved.StartsAt = &now
	return &approved
}

func rolloutPercentage(rollout domain.FlagRollout, now time.Time) float64 {
	if rollout.Type == domain.PERCENTAGE {
		return *rollout.Config.Percentage
	}
	percentage := 0.0
	for _, step := range rollout.Config.Steps {
		if now.Before(rollout.StartsAt.Add(time.Duration(step.AfterMinutes) * time.Minute)) {
			break
		}
		percentage = step.Percentage
	}
	return percentage
}
