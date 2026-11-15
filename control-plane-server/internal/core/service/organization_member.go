package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

type OrganizationMemberDomainService struct {
	organizations port.OrganizationRepository
	access        port.AccessRepository
}

func NewOrganizationMemberDomainService(organizations port.OrganizationRepository, access port.AccessRepository) *OrganizationMemberDomainService {
	return &OrganizationMemberDomainService{organizations: organizations, access: access}
}

func (s *OrganizationMemberDomainService) List(ctx context.Context, query domain.ListOrganizationMembersQuery) (domain.Page[domain.OrganizationMemberWithUser], error) {
	return s.organizations.FindMembers(ctx, query.OrganizationId, query.Page)
}

func (s *OrganizationMemberDomainService) SetRole(ctx context.Context, command domain.SetOrganizationMemberRoleCommand) (domain.OrganizationMemberWithUser, bool, error) {
	if err := validateOrganizationRole(command.Role); err != nil {
		return domain.OrganizationMemberWithUser{}, false, err
	}
	member, err := s.organizations.FindMember(ctx, command.OrganizationId, command.MemberId)
	if err != nil {
		return domain.OrganizationMemberWithUser{}, false, err
	}
	if member.Role == domain.OWNER || command.Role == domain.OWNER {
		if err := checkOrganizationOwner(ctx, s.organizations, command.OrganizationId, command.UserId, "only owners can grant or change the owner role"); err != nil {
			return domain.OrganizationMemberWithUser{}, false, err
		}
	}
	if member.Role == command.Role {
		current, err := s.organizations.FindMemberWithUser(ctx, command.OrganizationId, command.MemberId)
		return current, false, err
	}
	if member.Role == domain.OWNER && command.Role != domain.OWNER {
		if err := s.checkNotLastOwner(ctx, command.OrganizationId, command.MemberId); err != nil {
			return domain.OrganizationMemberWithUser{}, false, err
		}
	}
	updated, err := s.organizations.SetMemberRole(ctx, command.OrganizationId, command.MemberId, member.Role, command.Role, command.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OrganizationMemberWithUser{}, false, domain.ErrMemberChanged
	}
	return updated, err == nil, err
}

func (s *OrganizationMemberDomainService) Remove(ctx context.Context, command domain.RemoveOrganizationMemberCommand) (domain.OrganizationMemberWithUser, []uint64, error) {
	member, err := s.organizations.FindMember(ctx, command.OrganizationId, command.MemberId)
	if err != nil {
		return domain.OrganizationMemberWithUser{}, nil, err
	}
	if member.Role == domain.OWNER && command.UserId != command.MemberId {
		if err := checkOrganizationOwner(ctx, s.organizations, command.OrganizationId, command.UserId, "only owners can remove an owner"); err != nil {
			return domain.OrganizationMemberWithUser{}, nil, err
		}
	}
	if member.Role == domain.OWNER {
		if err := s.checkNotLastOwner(ctx, command.OrganizationId, command.MemberId); err != nil {
			return domain.OrganizationMemberWithUser{}, nil, err
		}
	}
	removed, err := s.organizations.DeleteMember(ctx, command.OrganizationId, command.MemberId, member.Role, command.UserId)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.OrganizationMemberWithUser{}, nil, domain.ErrMemberChanged
	}
	if err != nil {
		return domain.OrganizationMemberWithUser{}, nil, err
	}
	projectIds, err := s.access.DeleteMembershipsInOrganization(ctx, command.OrganizationId, command.MemberId, command.UserId)
	if err != nil {
		return domain.OrganizationMemberWithUser{}, nil, err
	}
	if len(projectIds) > 0 {
		slog.InfoContext(ctx, "Removing member from the organization's projects", "organization_id", command.OrganizationId, "member_id", command.MemberId, "project_ids", projectIds)
	}
	return removed, projectIds, nil
}

func (s *OrganizationMemberDomainService) Leave(ctx context.Context, command domain.LeaveOrganizationCommand) (domain.OrganizationMemberWithUser, []uint64, error) {
	return s.Remove(ctx, domain.RemoveOrganizationMemberCommand{UserId: command.UserId, OrganizationId: command.OrganizationId, MemberId: command.UserId})
}

func (s *OrganizationMemberDomainService) ListSoleOwned(ctx context.Context, userId uint64) ([]domain.OrganizationWithCounts, error) {
	return s.organizations.FindSoleOwnedByUser(ctx, userId)
}

func (s *OrganizationMemberDomainService) SoleOwner(ctx context.Context, organizationId uint64, userId uint64) (bool, error) {
	member, err := s.organizations.FindMember(ctx, organizationId, userId)
	if err != nil {
		return false, err
	}
	if member.Role != domain.OWNER {
		return false, nil
	}
	owners, err := s.organizations.FindOwners(ctx, organizationId)
	if err != nil {
		return false, err
	}
	return len(owners) == 1, nil
}

func (s *OrganizationMemberDomainService) CheckMember(ctx context.Context, organizationId uint64, userId uint64) error {
	_, err := s.organizations.FindMember(ctx, organizationId, userId)
	if errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("%w: you are no longer a member of the organization", domain.ErrForbidden)
	}
	return err
}

func (s *OrganizationMemberDomainService) ListMemberships(ctx context.Context, userId uint64) ([]domain.OrganizationMember, error) {
	return s.organizations.FindMembershipsByUser(ctx, userId)
}

func (s *OrganizationMemberDomainService) checkNotLastOwner(ctx context.Context, organizationId uint64, memberId uint64) error {
	owners, err := s.organizations.FindOwners(ctx, organizationId)
	if err != nil {
		return err
	}
	if len(owners) == 1 && owners[0].UserId == memberId {
		return domain.ErrLastOrganizationOwner
	}
	return nil
}

func checkOrganizationOwner(ctx context.Context, organizations port.OrganizationRepository, organizationId uint64, userId uint64, reason string) error {
	caller, err := organizations.FindMember(ctx, organizationId, userId)
	if err != nil {
		return err
	}
	if caller.Role != domain.OWNER {
		return fmt.Errorf("%w: %s", domain.ErrForbidden, reason)
	}
	return nil
}
