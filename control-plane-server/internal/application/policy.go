package application

import (
	"context"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/service"
)

type PolicyApplicationService struct {
	policies   *service.PolicyDomainService
	transactor port.Transactor
}

func NewPolicyApplicationService(policies *service.PolicyDomainService, transactor port.Transactor) *PolicyApplicationService {
	return &PolicyApplicationService{policies: policies, transactor: transactor}
}

func (s *PolicyApplicationService) ListPolicies(ctx context.Context, query domain.ListPoliciesQuery) (domain.Page[domain.Policy], error) {
	return s.policies.List(ctx, query)
}

func (s *PolicyApplicationService) CreatePolicy(ctx context.Context, command domain.CreatePolicyCommand) (domain.Policy, error) {
	return s.policies.Create(ctx, command)
}

func (s *PolicyApplicationService) UpdatePolicy(ctx context.Context, command domain.UpdatePolicyCommand) (domain.Policy, error) {
	return s.policies.Update(ctx, command)
}

func (s *PolicyApplicationService) DeletePolicy(ctx context.Context, command domain.DeletePolicyCommand) error {
	return s.transactor.WithinTx(ctx, func(ctx context.Context) error {
		return s.policies.Delete(ctx, command)
	})
}
