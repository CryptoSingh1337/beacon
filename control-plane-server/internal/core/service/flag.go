package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

var flagTypes = []domain.FlagType{domain.BOOLEAN, domain.STRING, domain.NUMBER, domain.JSON}

type FlagDomainService struct {
	flags  port.FlagRepository
	engine port.EvaluationEngine
	now    func() time.Time
}

func NewFlagDomainService(flags port.FlagRepository, engine port.EvaluationEngine) *FlagDomainService {
	return &FlagDomainService{flags: flags, engine: engine, now: time.Now}
}

func (s *FlagDomainService) Create(ctx context.Context, command domain.CreateFlagCommand) (domain.Flag, error) {
	if len(command.Key) > maxKeyLength || !keyPattern.MatchString(command.Key) {
		return domain.Flag{}, fmt.Errorf("%w: key must use only a-z, 0-9, _ and - and be at most %d characters", domain.ErrInvalidInput, maxKeyLength)
	}
	if !slices.Contains(flagTypes, command.Type) {
		return domain.Flag{}, fmt.Errorf("%w: type must be BOOLEAN, STRING, NUMBER or JSON", domain.ErrInvalidInput)
	}
	now := s.now()
	startsAt := now
	if command.StartsAt != nil {
		startsAt = *command.StartsAt
	}
	flag, err := s.validate(ctx, domain.Flag{
		EnvironmentId: command.EnvironmentId,
		Key:           command.Key,
		Name:          command.Name,
		Description:   command.Description,
		Type:          command.Type,
		Enabled:       command.Enabled,
		Expression:    command.Expression,
		Value:         command.Value,
		StartsAt:      startsAt,
		EndsAt:        command.EndsAt,
		Version:       1,
		CreatedBy:     command.UserId,
		CreatedAt:     now,
	})
	if err != nil {
		return domain.Flag{}, err
	}
	return s.flags.Create(ctx, flag)
}

func (s *FlagDomainService) List(ctx context.Context, query domain.ListFlagsQuery) (domain.Page[domain.Flag], error) {
	return s.flags.FindByEnvironment(ctx, query.EnvironmentId, query.Page)
}

func (s *FlagDomainService) Get(ctx context.Context, query domain.GetFlagQuery) (domain.Flag, error) {
	return s.flags.FindById(ctx, query.EnvironmentId, query.FlagId)
}

func (s *FlagDomainService) Update(ctx context.Context, command domain.UpdateFlagCommand) (domain.Flag, error) {
	stored, err := s.flags.FindById(ctx, command.EnvironmentId, command.FlagId)
	if err != nil {
		return domain.Flag{}, err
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
		Expression:    command.Expression,
		Value:         command.Value,
		StartsAt:      command.StartsAt,
		EndsAt:        command.EndsAt,
		Version:       command.Version,
		UpdatedBy:     &command.UserId,
	})
	if err != nil {
		return domain.Flag{}, err
	}
	updated, err := s.flags.Update(ctx, flag)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Flag{}, domain.ErrFlagChanged
	}
	return updated, err
}

func (s *FlagDomainService) Toggle(ctx context.Context, command domain.ToggleFlagCommand) (domain.Flag, error) {
	return s.flags.Toggle(ctx, command.EnvironmentId, command.FlagId, command.Enabled, command.UserId)
}

func (s *FlagDomainService) Delete(ctx context.Context, command domain.DeleteFlagCommand) error {
	_, err := s.flags.Delete(ctx, command.EnvironmentId, command.FlagId, command.UserId)
	return err
}

func (s *FlagDomainService) validate(ctx context.Context, flag domain.Flag) (domain.Flag, error) {
	name, err := validateName(flag.Name)
	if err != nil {
		return domain.Flag{}, err
	}
	value, err := validateFlagValue(flag.Type, flag.Value)
	if err != nil {
		return domain.Flag{}, err
	}
	var expression *string
	if flag.Expression != nil {
		if trimmed := strings.TrimSpace(*flag.Expression); trimmed != "" {
			if err := s.engine.Validate(ctx, trimmed); err != nil {
				return domain.Flag{}, err
			}
			expression = &trimmed
		}
	}
	if flag.EndsAt != nil && !flag.EndsAt.After(flag.StartsAt) {
		return domain.Flag{}, fmt.Errorf("%w: ends_at must be after starts_at", domain.ErrInvalidInput)
	}
	flag.Name, flag.Value, flag.Expression = name, value, expression
	return flag, nil
}

func validateFlagValue(flagType domain.FlagType, value string) (string, error) {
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
