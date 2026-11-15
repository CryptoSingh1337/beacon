package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type SegmentApplicationService struct {
	segments       *service.SegmentDomainService
	changeRequests *service.ChangeRequestDomainService
	audit          *service.AuditDomainService
	transactor     port.Transactor
}

func NewSegmentApplicationService(segments *service.SegmentDomainService, changeRequests *service.ChangeRequestDomainService, audit *service.AuditDomainService, transactor port.Transactor) *SegmentApplicationService {
	return &SegmentApplicationService{segments: segments, changeRequests: changeRequests, audit: audit, transactor: transactor}
}

func (s *SegmentApplicationService) ListSegments(ctx context.Context, query domain.ListSegmentsQuery) (domain.Page[domain.Segment], error) {
	return s.segments.List(ctx, query)
}

func (s *SegmentApplicationService) CreateSegment(ctx context.Context, command domain.CreateSegmentCommand) (domain.Segment, error) {
	var segment domain.Segment
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		segment, err = s.segments.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditSegmentCreated, segment.Id, segment.Key, command.UserId)
	})
	if err != nil {
		return domain.Segment{}, err
	}
	slog.InfoContext(ctx, "Created segment", "project_id", command.ProjectId, "segment_id", segment.Id)
	return segment, nil
}

func (s *SegmentApplicationService) UpdateSegment(ctx context.Context, command domain.UpdateSegmentCommand) (domain.Segment, *domain.ChangeRequestWithActors, error) {
	var segment domain.Segment
	var request *domain.ChangeRequestWithActors
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		environments, err := s.segments.ProtectedEnvironments(ctx, command.ProjectId, command.SegmentId)
		if err != nil {
			return err
		}
		if len(environments) == 0 {
			segment, err = s.applyUpdate(ctx, command)
			return err
		}
		checked, err := s.segments.CheckUpdate(ctx, command)
		if err != nil {
			return err
		}
		request, err = raiseChangeRequest(ctx, s.changeRequests, s.audit, domain.ChangeRequest{
			ProjectId:  command.ProjectId,
			Type:       domain.ChangeRequestSegmentUpdate,
			TargetName: checked.Key,
			Change: domain.ChangeRequestChange{
				SegmentId:   command.SegmentId,
				Version:     command.Version,
				Name:        command.Name,
				Description: command.Description,
				Expression:  command.Expression,
			},
			CreatedBy: command.UserId,
		})
		return err
	})
	if err != nil {
		return domain.Segment{}, nil, err
	}
	if request != nil {
		logRaised(ctx, *request)
		return domain.Segment{}, request, nil
	}
	slog.InfoContext(ctx, "Updated segment", "project_id", command.ProjectId, "segment_id", segment.Id, "version", segment.Version)
	return segment, nil, nil
}

func (s *SegmentApplicationService) applyUpdate(ctx context.Context, command domain.UpdateSegmentCommand) (domain.Segment, error) {
	segment, err := s.segments.Update(ctx, command)
	if err != nil {
		return domain.Segment{}, err
	}
	return segment, s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditSegmentUpdated, segment.Id, segment.Key, command.UserId)
}

func (s *SegmentApplicationService) protectedEnvironments(ctx context.Context, request domain.ChangeRequest) ([]domain.Environment, error) {
	return s.segments.ProtectedEnvironments(ctx, request.ProjectId, request.Change.SegmentId)
}

func (s *SegmentApplicationService) applyChange(ctx context.Context, request domain.ChangeRequest) error {
	change := request.Change
	_, err := s.applyUpdate(ctx, domain.UpdateSegmentCommand{
		UserId:      request.CreatedBy,
		ProjectId:   request.ProjectId,
		SegmentId:   change.SegmentId,
		Version:     change.Version,
		Name:        change.Name,
		Description: change.Description,
		Expression:  change.Expression,
	})
	return err
}

func (s *SegmentApplicationService) DeleteSegment(ctx context.Context, command domain.DeleteSegmentCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		segment, err := s.segments.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditSegmentDeleted, segment.Id, segment.Key, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted segment", "project_id", command.ProjectId, "segment_id", command.SegmentId)
	return nil
}

func (s *SegmentApplicationService) ListSegmentFlags(ctx context.Context, query domain.ListSegmentFlagsQuery) (domain.Page[domain.FlagRef], error) {
	return s.segments.ListFlags(ctx, query)
}
