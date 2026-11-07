package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type SegmentApplicationService struct {
	segments   *service.SegmentDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewSegmentApplicationService(segments *service.SegmentDomainService, audit *service.AuditDomainService, transactor port.Transactor) *SegmentApplicationService {
	return &SegmentApplicationService{segments: segments, audit: audit, transactor: transactor}
}

func (s *SegmentApplicationService) ListSegments(ctx context.Context, query domain.ListSegmentsQuery) (domain.Page[domain.Segment], error) {
	return s.segments.List(ctx, query)
}

func (s *SegmentApplicationService) CreateSegment(ctx context.Context, command domain.CreateSegmentCommand) (domain.Segment, error) {
	var segment domain.Segment
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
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

func (s *SegmentApplicationService) UpdateSegment(ctx context.Context, command domain.UpdateSegmentCommand) (domain.Segment, error) {
	var segment domain.Segment
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		segment, err = s.segments.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditSegmentUpdated, segment.Id, segment.Key, command.UserId)
	})
	if err != nil {
		return domain.Segment{}, err
	}
	slog.InfoContext(ctx, "Updated segment", "project_id", command.ProjectId, "segment_id", segment.Id, "version", segment.Version)
	return segment, nil
}

func (s *SegmentApplicationService) DeleteSegment(ctx context.Context, command domain.DeleteSegmentCommand) error {
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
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
