package service

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type AuditDomainService struct {
	events port.AuditEventRepository
}

func NewAuditDomainService(events port.AuditEventRepository) *AuditDomainService {
	return &AuditDomainService{events: events}
}

func (s *AuditDomainService) ListProjectEvents(ctx context.Context, query domain.ListProjectAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error) {
	return s.events.FindByProject(ctx, query.ProjectId, query.Page)
}

func (s *AuditDomainService) RecordProjectEvent(ctx context.Context, projectId uint64, eventType domain.AuditEventType, targetId uint64, targetName string, userId uint64) error {
	return s.events.Create(ctx, domain.AuditEvent{ProjectId: &projectId, Type: eventType, TargetId: targetId, TargetName: targetName, CreatedBy: userId})
}

func (s *AuditDomainService) RecordFlagEvent(ctx context.Context, projectId uint64, eventType domain.AuditEventType, flag domain.Flag, userId uint64) error {
	return s.events.Create(ctx, domain.AuditEvent{
		ProjectId:     &projectId,
		EnvironmentId: &flag.EnvironmentId,
		Type:          eventType,
		TargetId:      flag.Id,
		TargetName:    flag.Key,
		CreatedBy:     userId,
	})
}
