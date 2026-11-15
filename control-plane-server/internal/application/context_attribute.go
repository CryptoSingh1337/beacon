package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type ContextAttributeApplicationService struct {
	attributes *service.ContextAttributeDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewContextAttributeApplicationService(attributes *service.ContextAttributeDomainService, audit *service.AuditDomainService, transactor port.Transactor) *ContextAttributeApplicationService {
	return &ContextAttributeApplicationService{attributes: attributes, audit: audit, transactor: transactor}
}

func (s *ContextAttributeApplicationService) ListContextAttributes(ctx context.Context, query domain.ListContextAttributesQuery) (domain.Page[domain.ContextAttribute], error) {
	return s.attributes.List(ctx, query)
}

func (s *ContextAttributeApplicationService) CreateContextAttribute(ctx context.Context, command domain.CreateContextAttributeCommand) (domain.ContextAttribute, error) {
	var attribute domain.ContextAttribute
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		attribute, err = s.attributes.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditAttributeCreated, attribute.Id, attribute.Path, command.UserId)
	})
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	slog.InfoContext(ctx, "Created context attribute", "project_id", command.ProjectId, "attribute_id", attribute.Id)
	return attribute, nil
}

func (s *ContextAttributeApplicationService) ImportContextAttributes(ctx context.Context, command domain.ImportContextAttributesCommand) (domain.ContextAttributeImport, error) {
	var result domain.ContextAttributeImport
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		result, err = s.attributes.Import(ctx, command)
		if err != nil {
			return err
		}
		for _, attribute := range result.Added {
			if err := s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditAttributeCreated, attribute.Id, attribute.Path, command.UserId); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.ContextAttributeImport{}, err
	}
	ids := make([]uint64, 0, len(result.Added))
	for _, attribute := range result.Added {
		ids = append(ids, attribute.Id)
	}
	slog.InfoContext(ctx, "Imported context attributes", "project_id", command.ProjectId, "attribute_ids", ids, "skipped", len(result.Skipped))
	return result, nil
}

func (s *ContextAttributeApplicationService) UpdateContextAttribute(ctx context.Context, command domain.UpdateContextAttributeCommand) (domain.ContextAttribute, error) {
	var attribute domain.ContextAttribute
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		attribute, err = s.attributes.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditAttributeUpdated, attribute.Id, attribute.Path, command.UserId)
	})
	if err != nil {
		return domain.ContextAttribute{}, err
	}
	slog.InfoContext(ctx, "Updated context attribute", "project_id", command.ProjectId, "attribute_id", attribute.Id, "version", attribute.Version)
	return attribute, nil
}

func (s *ContextAttributeApplicationService) DeleteContextAttribute(ctx context.Context, command domain.DeleteContextAttributeCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		attribute, err := s.attributes.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditAttributeDeleted, attribute.Id, attribute.Path, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted context attribute", "project_id", command.ProjectId, "attribute_id", command.AttributeId)
	return nil
}

func (s *ContextAttributeApplicationService) ListContextAttributeFlags(ctx context.Context, query domain.ListContextAttributeFlagsQuery) (domain.Page[domain.FlagRef], error) {
	return s.attributes.ListFlags(ctx, query)
}

func (s *ContextAttributeApplicationService) ListContextAttributeSegments(ctx context.Context, query domain.ListContextAttributeSegmentsQuery) (domain.Page[domain.Segment], error) {
	return s.attributes.ListSegments(ctx, query)
}

func (s *ContextAttributeApplicationService) CheckRules(ctx context.Context, query domain.CheckRulesQuery) ([]domain.RuleCheck, error) {
	return s.attributes.Check(ctx, query)
}
