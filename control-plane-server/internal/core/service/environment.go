package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const maxEnvironmentKeyLength = 64

var environmentKeyPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

type EnvironmentDomainService struct {
	environments port.EnvironmentRepository
	flags        port.FlagRepository
	access       port.AccessRepository
	now          func() time.Time
}

func NewEnvironmentDomainService(environments port.EnvironmentRepository, flags port.FlagRepository, access port.AccessRepository) *EnvironmentDomainService {
	return &EnvironmentDomainService{environments: environments, flags: flags, access: access, now: time.Now}
}

func (s *EnvironmentDomainService) Create(ctx context.Context, command domain.CreateEnvironmentCommand) (domain.Environment, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Environment{}, err
	}
	key := strings.Join(strings.Fields(strings.ToLower(name)), "_")
	if len(key) > maxEnvironmentKeyLength || !environmentKeyPattern.MatchString(key) {
		return domain.Environment{}, fmt.Errorf("%w: name must use only letters, digits, spaces, _ and - and give a key of at most %d characters", domain.ErrInvalidInput, maxEnvironmentKeyLength)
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

func (s *EnvironmentDomainService) List(ctx context.Context, query domain.ListEnvironmentsQuery) ([]domain.Environment, error) {
	return s.environments.FindByProject(ctx, query.ProjectId)
}

func (s *EnvironmentDomainService) Get(ctx context.Context, query domain.GetEnvironmentQuery) (domain.Environment, error) {
	return s.environments.FindById(ctx, query.ProjectId, query.EnvironmentId)
}

func (s *EnvironmentDomainService) Update(ctx context.Context, command domain.UpdateEnvironmentCommand) (domain.Environment, error) {
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Environment{}, err
	}
	return s.environments.Update(ctx, domain.Environment{
		Id:          command.EnvironmentId,
		ProjectId:   command.ProjectId,
		Name:        name,
		Description: command.Description,
		UpdatedBy:   &command.UserId,
	})
}

func (s *EnvironmentDomainService) Delete(ctx context.Context, command domain.DeleteEnvironmentCommand) error {
	if _, err := s.environments.Delete(ctx, command.ProjectId, command.EnvironmentId, command.UserId); err != nil {
		return err
	}
	if err := s.flags.DeleteByEnvironment(ctx, command.EnvironmentId, command.UserId); err != nil {
		return err
	}
	return s.access.DeleteEnvironmentAccess(ctx, command.EnvironmentId, command.UserId)
}
