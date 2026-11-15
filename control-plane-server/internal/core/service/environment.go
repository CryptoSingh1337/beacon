package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type EnvironmentDomainService struct {
	environments   port.EnvironmentRepository
	flags          port.FlagRepository
	changeRequests port.ChangeRequestRepository
	now            func() time.Time
}

func NewEnvironmentDomainService(environments port.EnvironmentRepository, flags port.FlagRepository, changeRequests port.ChangeRequestRepository) *EnvironmentDomainService {
	return &EnvironmentDomainService{environments: environments, flags: flags, changeRequests: changeRequests, now: time.Now}
}

func (s *EnvironmentDomainService) Create(ctx context.Context, command domain.CreateEnvironmentCommand) (domain.Environment, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Environment{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Environment{}, err
	}
	key := strings.Join(strings.Fields(strings.ToLower(name)), "_")
	if len(key) > maxKeyLength || !keyPattern.MatchString(key) {
		return domain.Environment{}, fmt.Errorf("%w: name must use only letters, digits, spaces, _ and - and give a key of at most %d characters", domain.ErrInvalidInput, maxKeyLength)
	}
	return s.environments.Create(ctx, domain.Environment{
		ProjectId:   command.ProjectId,
		Key:         key,
		Name:        name,
		Description: command.Description,
		CreatedBy:   command.UserId,
		CreatedAt:   s.now(),
	})
}

func (s *EnvironmentDomainService) List(ctx context.Context, query domain.ListEnvironmentsQuery) (domain.Page[domain.Environment], error) {
	return s.environments.FindPageByProject(ctx, query.ProjectId, query.Page)
}

func (s *EnvironmentDomainService) Update(ctx context.Context, command domain.UpdateEnvironmentCommand) (domain.Environment, error) {
	stored, err := s.environments.FindById(ctx, command.ProjectId, command.EnvironmentId)
	if err != nil {
		return domain.Environment{}, err
	}
	if stored.Version != command.Version {
		return domain.Environment{}, domain.ErrEnvironmentChanged
	}
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Environment{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Environment{}, err
	}
	updated, err := s.environments.Update(ctx, domain.Environment{
		Id:          command.EnvironmentId,
		ProjectId:   command.ProjectId,
		Name:        name,
		Description: command.Description,
		Version:     command.Version,
		UpdatedBy:   &command.UserId,
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Environment{}, domain.ErrEnvironmentChanged
	}
	return updated, err
}

func (s *EnvironmentDomainService) SetProtection(ctx context.Context, command domain.SetEnvironmentProtectionCommand) (domain.Environment, bool, error) {
	stored, err := s.environments.FindById(ctx, command.ProjectId, command.EnvironmentId)
	if err != nil {
		return domain.Environment{}, false, err
	}
	if stored.Protected == command.Protected {
		return stored, false, nil
	}
	environment, err := s.environments.SetProtected(ctx, command.ProjectId, command.EnvironmentId, command.Protected, command.UserId)
	return environment, err == nil, err
}

func (s *EnvironmentDomainService) Delete(ctx context.Context, command domain.DeleteEnvironmentCommand) (domain.Environment, error) {
	environment, err := s.environments.Delete(ctx, command.ProjectId, command.EnvironmentId, command.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		if _, err := s.environments.FindById(ctx, command.ProjectId, command.EnvironmentId); err != nil {
			return domain.Environment{}, err
		}
		return domain.Environment{}, domain.ErrEnvironmentProtected
	}
	if err != nil {
		return domain.Environment{}, err
	}
	if err := s.flags.DeleteByEnvironment(ctx, command.EnvironmentId, command.UserId); err != nil {
		return domain.Environment{}, err
	}
	if err := s.changeRequests.DeleteByEnvironment(ctx, command.ProjectId, command.EnvironmentId, command.UserId); err != nil {
		return domain.Environment{}, err
	}
	return environment, nil
}
