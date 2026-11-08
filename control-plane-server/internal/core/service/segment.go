package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type SegmentDomainService struct {
	segments     port.SegmentRepository
	environments port.EnvironmentRepository
	flags        port.FlagRepository
	engine       port.EvaluationEngine
	now          func() time.Time
}

func NewSegmentDomainService(segments port.SegmentRepository, environments port.EnvironmentRepository, flags port.FlagRepository, engine port.EvaluationEngine) *SegmentDomainService {
	return &SegmentDomainService{segments: segments, environments: environments, flags: flags, engine: engine, now: time.Now}
}

func (s *SegmentDomainService) List(ctx context.Context, query domain.ListSegmentsQuery) (domain.Page[domain.Segment], error) {
	return s.segments.FindPageByProject(ctx, query.ProjectId, query.Page)
}

func (s *SegmentDomainService) Create(ctx context.Context, command domain.CreateSegmentCommand) (domain.Segment, error) {
	if err := validateKey(command.Key); err != nil {
		return domain.Segment{}, err
	}
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Segment{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Segment{}, err
	}
	expression, err := s.validateExpression(ctx, command.Expression)
	if err != nil {
		return domain.Segment{}, err
	}
	return s.segments.Create(ctx, domain.Segment{
		ProjectId:   command.ProjectId,
		Key:         command.Key,
		Name:        name,
		Description: command.Description,
		Expression:  expression,
		Version:     1,
		CreatedBy:   command.UserId,
		CreatedAt:   s.now(),
	})
}

func (s *SegmentDomainService) Update(ctx context.Context, command domain.UpdateSegmentCommand) (domain.Segment, error) {
	stored, err := s.segments.FindById(ctx, command.ProjectId, command.SegmentId)
	if err != nil {
		return domain.Segment{}, err
	}
	if stored.Version != command.Version {
		return domain.Segment{}, domain.ErrSegmentChanged
	}
	name, err := validateName(command.Name)
	if err != nil {
		return domain.Segment{}, err
	}
	if err := validateDescription(command.Description); err != nil {
		return domain.Segment{}, err
	}
	expression, err := s.validateExpression(ctx, command.Expression)
	if err != nil {
		return domain.Segment{}, err
	}
	updated, err := s.segments.Update(ctx, domain.Segment{
		Id:          command.SegmentId,
		ProjectId:   command.ProjectId,
		Name:        name,
		Description: command.Description,
		Expression:  expression,
		Version:     command.Version,
		UpdatedBy:   &command.UserId,
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Segment{}, domain.ErrSegmentChanged
	}
	return updated, err
}

func (s *SegmentDomainService) Delete(ctx context.Context, command domain.DeleteSegmentCommand) (domain.Segment, error) {
	segment, err := s.segments.LockById(ctx, command.ProjectId, command.SegmentId)
	if err != nil {
		return domain.Segment{}, err
	}
	environments, err := s.environments.FindByProject(ctx, command.ProjectId)
	if err != nil {
		return domain.Segment{}, err
	}
	environmentIds := make([]uint64, 0, len(environments))
	for _, environment := range environments {
		environmentIds = append(environmentIds, environment.Id)
	}
	page := domain.PageRequest{Limit: domain.MaxPageLimit}
	for {
		flags, err := s.flags.FindBySegmentText(ctx, environmentIds, segmentText(segment.Key), page)
		if err != nil {
			return domain.Segment{}, err
		}
		for _, flag := range flags.Items {
			uses, err := s.usesSegment(ctx, flag, segment.Key)
			if err != nil {
				return domain.Segment{}, err
			}
			if uses {
				return domain.Segment{}, domain.ErrSegmentInUse
			}
		}
		if flags.NextCursor == nil {
			break
		}
		page.Cursor = *flags.NextCursor
	}
	return s.segments.Delete(ctx, command.ProjectId, command.SegmentId, command.UserId)
}

func (s *SegmentDomainService) ListFlags(ctx context.Context, query domain.ListSegmentFlagsQuery) (domain.Page[domain.FlagRef], error) {
	segment, err := s.segments.FindById(ctx, query.Access.ProjectId, query.SegmentId)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	environments, err := s.environments.FindByProject(ctx, query.Access.ProjectId)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	environmentIds, environmentKeys, err := readableEnvironments(query.Access, environments)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	if len(environmentIds) == 0 {
		return domain.Page[domain.FlagRef]{Items: []domain.FlagRef{}}, nil
	}
	flags, err := s.flags.FindBySegmentText(ctx, environmentIds, segmentText(segment.Key), query.Page)
	if err != nil {
		return domain.Page[domain.FlagRef]{}, err
	}
	refs := make([]domain.FlagRef, 0, len(flags.Items))
	for _, flag := range flags.Items {
		uses, err := s.usesSegment(ctx, flag, segment.Key)
		if err != nil {
			return domain.Page[domain.FlagRef]{}, err
		}
		if uses {
			refs = append(refs, domain.FlagRef{Id: flag.Id, Key: flag.Key, Name: flag.Name, EnvironmentId: flag.EnvironmentId, EnvironmentKey: environmentKeys[flag.EnvironmentId]})
		}
	}
	return domain.Page[domain.FlagRef]{Items: refs, NextCursor: flags.NextCursor}, nil
}

func (s *SegmentDomainService) validateExpression(ctx context.Context, expression string) (string, error) {
	trimmed := strings.TrimSpace(expression)
	if trimmed == "" {
		return "", fmt.Errorf("%w: expression is required", domain.ErrInvalidInput)
	}
	inspection, err := s.engine.Inspect(ctx, trimmed)
	if err != nil {
		return "", err
	}
	if len(inspection.Segments) > 0 {
		return "", fmt.Errorf("%w: a segment can't refer to another segment", domain.ErrInvalidInput)
	}
	return trimmed, nil
}

func (s *SegmentDomainService) usesSegment(ctx context.Context, flag domain.Flag, key string) (bool, error) {
	keys, _, err := segmentKeys(ctx, s.engine, flag.Rules)
	return slices.Contains(keys, key), err
}

func segmentText(key string) string {
	return `"` + key + `"`
}
