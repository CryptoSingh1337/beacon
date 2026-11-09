package application

import (
	"context"
	"errors"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type ChangeRequestApplicationService struct {
	changeRequests *service.ChangeRequestDomainService
	segmentChecks  *service.SegmentDomainService
	flags          *FlagApplicationService
	segments       *SegmentApplicationService
	audit          *service.AuditDomainService
	transactor     port.Transactor
}

func NewChangeRequestApplicationService(changeRequests *service.ChangeRequestDomainService, segmentChecks *service.SegmentDomainService, flags *FlagApplicationService, segments *SegmentApplicationService, audit *service.AuditDomainService, transactor port.Transactor) *ChangeRequestApplicationService {
	return &ChangeRequestApplicationService{changeRequests: changeRequests, segmentChecks: segmentChecks, flags: flags, segments: segments, audit: audit, transactor: transactor}
}

func (s *ChangeRequestApplicationService) ListChangeRequests(ctx context.Context, query domain.ListChangeRequestsQuery) (domain.Page[domain.ChangeRequestWithActors], error) {
	return s.changeRequests.List(ctx, query)
}

func (s *ChangeRequestApplicationService) GetChangeRequest(ctx context.Context, query domain.GetChangeRequestQuery) (domain.ChangeRequestWithActors, error) {
	return s.changeRequests.Get(ctx, query)
}

func (s *ChangeRequestApplicationService) ApproveChangeRequest(ctx context.Context, command domain.ApproveChangeRequestCommand) (domain.ChangeRequestWithActors, error) {
	var approved domain.ChangeRequestWithActors
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		request, err := s.changeRequests.LockPending(ctx, command.Access, command.ChangeRequestId)
		if err != nil {
			return err
		}
		segmentEnvironments, err := s.segmentEnvironments(ctx, request)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrSegmentChanged
		}
		if err != nil {
			return err
		}
		if err := s.changeRequests.AuthorizeApproval(ctx, command.Access, command.UserId, request, segmentEnvironments); err != nil {
			return err
		}
		if err := s.audit.RecordChangeRequestEvent(ctx, domain.AuditChangeRequestApproved, request, command.UserId); err != nil {
			return err
		}
		if request.Type == domain.ChangeRequestSegmentUpdate {
			err = s.segments.applyChange(ctx, request)
		} else {
			err = s.flags.applyChange(ctx, request, command.Access)
		}
		if err != nil {
			return err
		}
		approved, err = s.changeRequests.Resolve(ctx, request, domain.ChangeRequestApplied, command.UserId)
		return err
	})
	if err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	slog.InfoContext(ctx, "Approved change request", "project_id", approved.ProjectId, "change_request_id", approved.Id, "type", approved.Type)
	return approved, nil
}

func (s *ChangeRequestApplicationService) CloseChangeRequest(ctx context.Context, command domain.CloseChangeRequestCommand) (domain.ChangeRequestWithActors, error) {
	var closed domain.ChangeRequestWithActors
	err := s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		request, err := s.changeRequests.LockPending(ctx, command.Access, command.ChangeRequestId)
		if err != nil {
			return err
		}
		segmentEnvironments, err := s.segmentEnvironments(ctx, request)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if err := s.changeRequests.AuthorizeClose(ctx, command.Access, command.UserId, request, segmentEnvironments); err != nil {
			return err
		}
		if err := s.audit.RecordChangeRequestEvent(ctx, domain.AuditChangeRequestClosed, request, command.UserId); err != nil {
			return err
		}
		closed, err = s.changeRequests.Resolve(ctx, request, domain.ChangeRequestClosed, command.UserId)
		return err
	})
	if err != nil {
		return domain.ChangeRequestWithActors{}, err
	}
	slog.InfoContext(ctx, "Closed change request", "project_id", closed.ProjectId, "change_request_id", closed.Id, "type", closed.Type)
	return closed, nil
}

func (s *ChangeRequestApplicationService) segmentEnvironments(ctx context.Context, request domain.ChangeRequest) ([]domain.Environment, error) {
	if request.Type != domain.ChangeRequestSegmentUpdate {
		return nil, nil
	}
	return s.segmentChecks.ProtectedEnvironments(ctx, request.ProjectId, request.Change.SegmentId)
}

func raiseChangeRequest(ctx context.Context, changeRequests *service.ChangeRequestDomainService, audit *service.AuditDomainService, request domain.ChangeRequest) (*domain.ChangeRequestWithActors, error) {
	raised, err := changeRequests.Raise(ctx, request)
	if err != nil {
		return nil, err
	}
	if err := audit.RecordChangeRequestEvent(ctx, domain.AuditChangeRequestCreated, raised.ChangeRequest, request.CreatedBy); err != nil {
		return nil, err
	}
	return &raised, nil
}

func logRaised(ctx context.Context, request domain.ChangeRequestWithActors) {
	slog.InfoContext(ctx, "Raised change request", "project_id", request.ProjectId, "change_request_id", request.Id, "type", request.Type)
}
