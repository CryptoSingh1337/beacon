package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type AuditApplicationService struct {
	audit *service.AuditDomainService
}

func NewAuditApplicationService(audit *service.AuditDomainService) *AuditApplicationService {
	return &AuditApplicationService{audit: audit}
}

func (s *AuditApplicationService) ListProjectAuditEvents(ctx context.Context, query domain.ListProjectAuditEventsQuery) (domain.Page[domain.AuditEventWithActor], error) {
	return s.audit.ListProjectEvents(ctx, query)
}
