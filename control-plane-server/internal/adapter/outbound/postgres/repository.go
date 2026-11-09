package postgres

import (
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(pool *pgxpool.Pool) port.Repositories {
	return port.Repositories{
		UserRepository:                   NewUserRepository(pool),
		UserIdentityRepository:           NewUserIdentityRepository(pool),
		UserMetadataRepository:           NewUserMetadataRepository(pool),
		UserTotpRepository:               NewUserTotpRepository(pool),
		UserRecoveryCodeRepository:       NewUserRecoveryCodeRepository(pool),
		ProjectRepository:                NewProjectRepository(pool),
		EnvironmentRepository:            NewEnvironmentRepository(pool),
		FlagRepository:                   NewFlagRepository(pool),
		FlagVersionRepository:            NewFlagVersionRepository(pool),
		ActionRepository:                 NewActionRepository(pool),
		PolicyRepository:                 NewPolicyRepository(pool),
		RoleRepository:                   NewRoleRepository(pool),
		AccessRepository:                 NewAccessRepository(pool),
		InvitationRepository:             NewInvitationRepository(pool),
		ApiKeyRepository:                 NewApiKeyRepository(pool),
		UserApiKeyRepository:             NewUserApiKeyRepository(pool),
		OAuthClientRepository:            NewOAuthClientRepository(pool),
		OAuthCodeRepository:              NewOAuthCodeRepository(pool),
		OAuthGrantRepository:             NewOAuthGrantRepository(pool),
		OrganizationRepository:           NewOrganizationRepository(pool),
		OrganizationInvitationRepository: NewOrganizationInvitationRepository(pool),
		ContextAttributeRepository:       NewContextAttributeRepository(pool),
		RolloutStrategyRepository:        NewRolloutStrategyRepository(pool),
		SegmentRepository:                NewSegmentRepository(pool),
		ChangeRequestRepository:          NewChangeRequestRepository(pool),
		AuditEventRepository:             NewAuditEventRepository(pool),
	}
}
