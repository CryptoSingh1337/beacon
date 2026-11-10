package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type ChangeRequestDomainService struct {
	requests     port.ChangeRequestRepository
	environments port.EnvironmentRepository
	now          func() time.Time
}

func NewChangeRequestDomainService(requests port.ChangeRequestRepository, environments port.EnvironmentRepository) *ChangeRequestDomainService {
	return &ChangeRequestDomainService{requests: requests, environments: environments, now: time.Now}
}

func (s *ChangeRequestDomainService) Raise(ctx context.Context, request domain.ChangeRequest) (domain.ChangeRequestWithActors, error) {
	if request.EnvironmentId != nil {
		if _, err := s.environments.LockById(ctx, request.ProjectId, *request.EnvironmentId); err != nil {
			return domain.ChangeRequestWithActors{}, err
		}
	}
	pending, err := s.requests.FindPending(ctx, request.ProjectId, request.EnvironmentId)
	if err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	for _, waiting := range pending {
		if target, shared := sharedTarget(request, waiting); shared {
			return domain.ChangeRequestWithActors{}, fmt.Errorf("%s: %w (#%d)", target, domain.ErrChangeRequestPending, waiting.Id)
		}
	}
	request.Status = domain.ChangeRequestPending
	request.Change.Schema = domain.ChangeRequestSchema
	request.CreatedAt = s.now()
	created, err := s.requests.Create(ctx, request)
	if err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	return s.requests.FindById(ctx, created.ProjectId, created.Id)
}

func sharedTarget(request domain.ChangeRequest, waiting domain.ChangeRequest) (string, bool) {
	if request.Type == domain.ChangeRequestSegmentUpdate || waiting.Type == domain.ChangeRequestSegmentUpdate {
		shared := request.Type == waiting.Type && request.Change.SegmentId == waiting.Change.SegmentId
		return waiting.TargetName, shared
	}
	waitingKeys := changeRequestFlagKeys(waiting)
	for _, key := range changeRequestFlagKeys(request) {
		if slices.Contains(waitingKeys, key) {
			return key, true
		}
	}
	return "", false
}

func changeRequestFlagKeys(request domain.ChangeRequest) []string {
	switch request.Type {
	case domain.ChangeRequestFlagCreate:
		return []string{request.Change.Key}
	case domain.ChangeRequestFlagArchive, domain.ChangeRequestFlagUnarchive, domain.ChangeRequestFlagPromote:
		keys := make([]string, 0, len(request.Change.Flags))
		for _, flag := range request.Change.Flags {
			keys = append(keys, flag.Key)
		}
		return keys
	}
	return []string{request.TargetName}
}

func (s *ChangeRequestDomainService) List(ctx context.Context, query domain.ListChangeRequestsQuery) (domain.Page[domain.ChangeRequestWithActors], error) {
	environments, err := s.environments.FindByProject(ctx, query.Access.ProjectId)
	if err != nil {
		return domain.Page[domain.ChangeRequestWithActors]{}, err
	}
	readableIds, _, err := readableEnvironments(query.Access, environments)
	if err != nil {
		return domain.Page[domain.ChangeRequestWithActors]{}, err
	}
	filter := domain.ChangeRequestFilter{Status: query.Status, EnvironmentId: query.EnvironmentId, ReadableEnvironmentIds: readableIds}
	return s.requests.FindPageByProject(ctx, query.Access.ProjectId, filter, query.Page)
}

func (s *ChangeRequestDomainService) Get(ctx context.Context, query domain.GetChangeRequestQuery) (domain.ChangeRequestWithActors, error) {
	request, err := s.requests.FindById(ctx, query.Access.ProjectId, query.ChangeRequestId)
	if err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	if err := s.checkReadable(ctx, query.Access, request.EnvironmentId); err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	return request, nil
}

func (s *ChangeRequestDomainService) LockPending(ctx context.Context, access domain.Access, id uint64) (domain.ChangeRequest, error) {
	request, err := s.requests.LockById(ctx, access.ProjectId, id)
	if err != nil {
		return domain.ChangeRequest{}, err
	}
	if err := s.checkReadable(ctx, access, request.EnvironmentId); err != nil {
		return domain.ChangeRequest{}, err
	}
	if request.Status != domain.ChangeRequestPending {
		return domain.ChangeRequest{}, domain.ErrChangeRequestNotPending
	}
	return request, nil
}

func (s *ChangeRequestDomainService) AuthorizeApproval(ctx context.Context, access domain.Access, userId uint64, request domain.ChangeRequest, segmentEnvironments []domain.Environment) error {
	if request.CreatedBy == userId && !access.Owner {
		return fmt.Errorf("%w: you can't approve your own change request", domain.ErrForbidden)
	}
	return s.authorize(ctx, access, request, segmentEnvironments)
}

func (s *ChangeRequestDomainService) AuthorizeClose(ctx context.Context, access domain.Access, userId uint64, request domain.ChangeRequest, segmentEnvironments []domain.Environment) error {
	if request.CreatedBy == userId {
		return nil
	}
	return s.authorize(ctx, access, request, segmentEnvironments)
}

func (s *ChangeRequestDomainService) Resolve(ctx context.Context, request domain.ChangeRequest, status domain.ChangeRequestStatus, userId uint64) (domain.ChangeRequestWithActors, error) {
	if err := s.requests.SetStatus(ctx, request.ProjectId, request.Id, status, userId); err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	return s.requests.FindById(ctx, request.ProjectId, request.Id)
}

func (s *ChangeRequestDomainService) authorize(ctx context.Context, access domain.Access, request domain.ChangeRequest, segmentEnvironments []domain.Environment) error {
	if request.EnvironmentId != nil {
		environment, err := s.environments.FindById(ctx, access.ProjectId, *request.EnvironmentId)
		if err != nil {
			return err
		}
		return decide(access, domain.ChangeRequestApprove, domain.EnvironmentResource(access.ProjectKey, environment.Key))
	}
	if len(segmentEnvironments) == 0 {
		return decide(access, domain.SegmentManage, domain.ProjectResource(access.ProjectKey))
	}
	for _, environment := range segmentEnvironments {
		if err := decide(access, domain.ChangeRequestApprove, domain.EnvironmentResource(access.ProjectKey, environment.Key)); err != nil {
			return err
		}
	}
	return nil
}

func (s *ChangeRequestDomainService) checkReadable(ctx context.Context, access domain.Access, environmentId *uint64) error {
	if environmentId == nil {
		return nil
	}
	environment, err := s.environments.FindById(ctx, access.ProjectId, *environmentId)
	if err != nil {
		return err
	}
	err = decide(access, domain.EnvironmentRead, domain.EnvironmentResource(access.ProjectKey, environment.Key))
	if errors.Is(err, domain.ErrForbidden) {
		return domain.ErrNotFound
	}
	return err
}
