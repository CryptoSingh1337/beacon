package application

import (
	"context"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type PolicyApplicationService struct {
	policies   *service.PolicyDomainService
	audit      *service.AuditDomainService
	transactor port.Transactor
}

func NewPolicyApplicationService(policies *service.PolicyDomainService, audit *service.AuditDomainService, transactor port.Transactor) *PolicyApplicationService {
	return &PolicyApplicationService{policies: policies, audit: audit, transactor: transactor}
}

func (s *PolicyApplicationService) ListPolicies(ctx context.Context, query domain.ListPoliciesQuery) (domain.Page[domain.Policy], error) {
	return s.policies.List(ctx, query)
}

func (s *PolicyApplicationService) CreatePolicy(ctx context.Context, command domain.CreatePolicyCommand) (domain.Policy, error) {
	var policy domain.Policy
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		policy, err = s.policies.Create(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditPolicyCreated, policy.Id, policy.Name, command.UserId)
	})
	if err != nil {
		return domain.Policy{}, err
	}
	slog.InfoContext(ctx, "Created policy", "project_id", command.ProjectId, "policy_id", policy.Id)
	return policy, nil
}

func (s *PolicyApplicationService) UpdatePolicy(ctx context.Context, command domain.UpdatePolicyCommand) (domain.Policy, error) {
	var policy domain.Policy
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		var err error
		policy, err = s.policies.Update(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditPolicyUpdated, policy.Id, policy.Name, command.UserId)
	})
	if err != nil {
		return domain.Policy{}, err
	}
	slog.InfoContext(ctx, "Updated policy", "project_id", command.ProjectId, "policy_id", policy.Id, "version", policy.Version)
	return policy, nil
}

func (s *PolicyApplicationService) DeletePolicy(ctx context.Context, command domain.DeletePolicyCommand) error {
	err := s.transactor.WithinProjectTx(ctx, command.ProjectId, func(ctx context.Context) error {
		policy, err := s.policies.Delete(ctx, command)
		if err != nil {
			return err
		}
		return s.audit.RecordProjectEvent(ctx, command.ProjectId, domain.AuditPolicyDeleted, policy.Id, policy.Name, command.UserId)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Deleted policy", "project_id", command.ProjectId, "policy_id", command.PolicyId)
	return nil
}
