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

func (s *AuditDomainService) ListOrganizationEvents(ctx context.Context, query domain.ListOrganizationAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error) {
	return s.events.FindByOrganization(ctx, query.OrganizationId, query.Page)
}

func (s *AuditDomainService) RecordOrganizationEvent(ctx context.Context, organizationId uint64, eventType domain.AuditEventType, targetId uint64, targetName string, userId uint64) error {
	return s.record(ctx, domain.AuditEvent{OrganizationId: &organizationId, Type: eventType, TargetId: targetId, TargetName: targetName, CreatedBy: userId})
}

func (s *AuditDomainService) RecordProjectLifecycleEvent(ctx context.Context, eventType domain.AuditEventType, project domain.Project, userId uint64) error {
	return s.RecordProjectLifecycleEvents(ctx, eventType, []domain.Project{project}, userId)
}

func (s *AuditDomainService) RecordProjectLifecycleEvents(ctx context.Context, eventType domain.AuditEventType, projects []domain.Project, userId uint64) error {
	events := make([]domain.AuditEvent, 0, len(projects))
	for _, project := range projects {
		events = append(events, domain.AuditEvent{
			OrganizationId: &project.OrganizationId,
			ProjectId:      &project.Id,
			Type:           eventType,
			TargetId:       project.Id,
			TargetName:     project.Name,
			CreatedBy:      userId,
		})
	}
	return s.record(ctx, events...)
}

func (s *AuditDomainService) RecordProjectEvent(ctx context.Context, projectId uint64, eventType domain.AuditEventType, targetId uint64, targetName string, userId uint64) error {
	return s.record(ctx, domain.AuditEvent{ProjectId: &projectId, Type: eventType, TargetId: targetId, TargetName: targetName, CreatedBy: userId})
}

func (s *AuditDomainService) RecordAttributeEvents(ctx context.Context, projectId uint64, eventType domain.AuditEventType, attributes []domain.ContextAttribute, userId uint64) error {
	events := make([]domain.AuditEvent, 0, len(attributes))
	for _, attribute := range attributes {
		events = append(events, domain.AuditEvent{ProjectId: &projectId, Type: eventType, TargetId: attribute.Id, TargetName: attribute.Path, CreatedBy: userId})
	}
	return s.record(ctx, events...)
}

func (s *AuditDomainService) RecordFlagEvent(ctx context.Context, projectId uint64, eventType domain.AuditEventType, flag domain.Flag, userId uint64) error {
	return s.RecordFlagEvents(ctx, projectId, eventType, []domain.Flag{flag}, userId)
}

func (s *AuditDomainService) RecordFlagEvents(ctx context.Context, projectId uint64, eventType domain.AuditEventType, flags []domain.Flag, userId uint64) error {
	events := make([]domain.AuditEvent, 0, len(flags))
	for _, flag := range flags {
		events = append(events, domain.AuditEvent{
			ProjectId:     &projectId,
			EnvironmentId: &flag.EnvironmentId,
			Type:          eventType,
			TargetId:      flag.Id,
			TargetName:    flag.Key,
			CreatedBy:     userId,
		})
	}
	return s.record(ctx, events...)
}

func (s *AuditDomainService) RecordChangeRequestEvent(ctx context.Context, eventType domain.AuditEventType, request domain.ChangeRequest, userId uint64) error {
	return s.record(ctx, domain.AuditEvent{
		ProjectId:     &request.ProjectId,
		EnvironmentId: request.EnvironmentId,
		Type:          eventType,
		TargetId:      request.Id,
		TargetName:    request.TargetName,
		CreatedBy:     userId,
	})
}

func (s *AuditDomainService) record(ctx context.Context, events ...domain.AuditEvent) error {
	apiKeyId, mcp := domain.ApiKeyIdFrom(ctx), domain.McpFrom(ctx)
	for i := range events {
		events[i].ApiKeyId, events[i].Mcp = apiKeyId, mcp
	}
	return s.events.Create(ctx, events)
}
