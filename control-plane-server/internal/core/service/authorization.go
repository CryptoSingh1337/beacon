package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type AuthorizationDomainService struct {
	access        port.AccessRepository
	actions       port.ActionRepository
	organizations port.OrganizationRepository
}

func NewAuthorizationDomainService(access port.AccessRepository, actions port.ActionRepository, organizations port.OrganizationRepository) *AuthorizationDomainService {
	return &AuthorizationDomainService{access: access, actions: actions, organizations: organizations}
}

func (s *AuthorizationDomainService) GetTarget(ctx context.Context, query domain.GetTargetQuery) (domain.Target, error) {
	target, err := s.access.FindTarget(ctx, query.UserId, query.ProjectKey, query.EnvironmentId)
	if errors.Is(err, domain.ErrNotFound) {
		slog.DebugContext(ctx, "Authorization decided", "allowed", false, "reason", "no such project or environment, or not a project member or organization owner or admin")
	}
	return target, err
}

func (s *AuthorizationDomainService) Authorize(ctx context.Context, query domain.AuthorizeQuery) error {
	reason, statement, err := judge(query.Access, query.Action, query.Resource)
	if slog.Default().Enabled(ctx, slog.LevelDebug) {
		args := []any{"allowed", err == nil, "reason", reason, "roles", query.Access.Roles}
		if statement != nil {
			args = append(args, "statement_actions", statement.Actions, "statement_resources", statement.Resources)
		}
		slog.DebugContext(ctx, "Authorization decided", args...)
	}
	return err
}

func (s *AuthorizationDomainService) AuthorizeOrganization(ctx context.Context, query domain.AuthorizeOrganizationQuery) error {
	member, err := s.organizations.FindMember(ctx, query.OrganizationId, query.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		slog.DebugContext(ctx, "Authorization decided", "allowed", false, "reason", "not an organization member")
	}
	if err != nil {
		return err
	}
	allowed := slices.Contains(domain.OrganizationRoleActions[member.Role], query.Action)
	slog.DebugContext(ctx, "Authorization decided", "allowed", allowed, "role", member.Role)
	if !allowed {
		return fmt.Errorf("%w: %s", domain.ErrForbidden, query.Action)
	}
	return nil
}

func (s *AuthorizationDomainService) ListProjectAccess(ctx context.Context, query domain.ListProjectAccessQuery) ([]domain.Access, error) {
	accesses, err := s.access.FindAccess(ctx, query.UserId)
	if err != nil {
		return nil, err
	}
	return readable(accesses)
}

func (s *AuthorizationDomainService) GetProjectAccess(ctx context.Context, query domain.GetProjectAccessQuery) (domain.Access, error) {
	return s.access.FindProjectAccess(ctx, query.UserId, query.ProjectId)
}

func (s *AuthorizationDomainService) ListActions(ctx context.Context) ([]domain.Action, error) {
	return s.actions.FindAll(ctx)
}
