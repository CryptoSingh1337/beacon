package postgres

import "github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"

func toUserDomain(e UserEntity) domain.User {
	return domain.User{
		Id:                e.Id,
		Name:              e.Name,
		Email:             e.Email,
		Password:          e.Password,
		Image:             e.Image,
		EmailVerifiedAt:   e.EmailVerifiedAt,
		PasswordChangedAt: e.PasswordChangedAt,
		LockedUntil:       e.LockedUntil,
		Version:           e.Version,
		IsDeleted:         e.IsDeleted,
		CreatedAt:         e.CreatedAt,
		UpdatedAt:         e.UpdatedAt,
	}
}

func toUserEntity(d domain.User) UserEntity {
	return UserEntity{
		Id:                d.Id,
		Name:              d.Name,
		Email:             d.Email,
		Password:          d.Password,
		Image:             d.Image,
		EmailVerifiedAt:   d.EmailVerifiedAt,
		PasswordChangedAt: d.PasswordChangedAt,
		LockedUntil:       d.LockedUntil,
		Version:           d.Version,
		IsDeleted:         d.IsDeleted,
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
	}
}

func toUserIdentityDomain(e UserIdentityEntity) domain.UserIdentity {
	return domain.UserIdentity{
		Id:              e.Id,
		UserId:          e.UserId,
		Provider:        e.Provider,
		ProviderSubject: e.ProviderSubject,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func toUserIdentityEntity(d domain.UserIdentity) UserIdentityEntity {
	return UserIdentityEntity{
		Id:              d.Id,
		UserId:          d.UserId,
		Provider:        d.Provider,
		ProviderSubject: d.ProviderSubject,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

func toUserMetadataDomain(e UserMetadataEntity) domain.UserMetadata {
	return domain.UserMetadata{
		Id:        e.Id,
		UserId:    e.UserId,
		Key:       e.Key,
		Value:     e.Value,
		IsDeleted: e.IsDeleted,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toUserMetadataEntity(d domain.UserMetadata) UserMetadataEntity {
	return UserMetadataEntity{
		Id:        d.Id,
		UserId:    d.UserId,
		Key:       d.Key,
		Value:     d.Value,
		IsDeleted: d.IsDeleted,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func toRoleDomain(e RoleEntity) domain.Role {
	return domain.Role{
		Id:          e.Id,
		Name:        e.Name,
		Description: e.Description,
		IsDeleted:   e.IsDeleted,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toRoleEntity(d domain.Role) RoleEntity {
	return RoleEntity{
		Id:          d.Id,
		Name:        d.Name,
		Description: d.Description,
		IsDeleted:   d.IsDeleted,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toPermissionDomain(e PermissionEntity) domain.Permission {
	return domain.Permission{
		Id:          e.Id,
		Name:        e.Name,
		Description: e.Description,
		IsDeleted:   e.IsDeleted,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toPermissionEntity(d domain.Permission) PermissionEntity {
	return PermissionEntity{
		Id:          d.Id,
		Name:        d.Name,
		Description: d.Description,
		IsDeleted:   d.IsDeleted,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toRolePermissionDomain(e RolePermissionEntity) domain.RolePermission {
	return domain.RolePermission{
		Id:           e.Id,
		RoleId:       e.RoleId,
		PermissionId: e.PermissionId,
		IsDeleted:    e.IsDeleted,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

func toRolePermissionEntity(d domain.RolePermission) RolePermissionEntity {
	return RolePermissionEntity{
		Id:           d.Id,
		RoleId:       d.RoleId,
		PermissionId: d.PermissionId,
		IsDeleted:    d.IsDeleted,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}

func toUserSubjectRoleDomain(e UserSubjectRoleEntity) domain.UserSubjectRole {
	return domain.UserSubjectRole{
		Id:          e.Id,
		UserId:      e.UserId,
		RoleId:      e.RoleId,
		SubjectId:   e.SubjectId,
		SubjectType: e.SubjectType,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toUserSubjectRoleEntity(d domain.UserSubjectRole) UserSubjectRoleEntity {
	return UserSubjectRoleEntity{
		Id:          d.Id,
		UserId:      d.UserId,
		RoleId:      d.RoleId,
		SubjectId:   d.SubjectId,
		SubjectType: d.SubjectType,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toUserPermissionOverrideDomain(e UserPermissionOverrideEntity) domain.UserPermissionOverride {
	return domain.UserPermissionOverride{
		Id:           e.Id,
		UserId:       e.UserId,
		PermissionId: e.PermissionId,
		Effect:       e.Effect,
		SubjectType:  e.SubjectType,
		SubjectId:    e.SubjectId,
		IsDeleted:    e.IsDeleted,
		CreatedBy:    e.CreatedBy,
		UpdatedBy:    e.UpdatedBy,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

func toUserPermissionOverrideEntity(d domain.UserPermissionOverride) UserPermissionOverrideEntity {
	return UserPermissionOverrideEntity{
		Id:           d.Id,
		UserId:       d.UserId,
		PermissionId: d.PermissionId,
		Effect:       d.Effect,
		SubjectType:  d.SubjectType,
		SubjectId:    d.SubjectId,
		IsDeleted:    d.IsDeleted,
		CreatedBy:    d.CreatedBy,
		UpdatedBy:    d.UpdatedBy,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}

func toInvitationDomain(e InvitationEntity) domain.Invitation {
	return domain.Invitation{
		Id:         e.Id,
		ProjectId:  e.ProjectId,
		Email:      e.Email,
		RoleId:     e.RoleId,
		TokenHash:  e.TokenHash,
		ExpiresAt:  e.ExpiresAt,
		AcceptedAt: e.AcceptedAt,
		IsDeleted:  e.IsDeleted,
		CreatedBy:  e.CreatedBy,
		UpdatedBy:  e.UpdatedBy,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
	}
}

func toInvitationEntity(d domain.Invitation) InvitationEntity {
	return InvitationEntity{
		Id:         d.Id,
		ProjectId:  d.ProjectId,
		Email:      d.Email,
		RoleId:     d.RoleId,
		TokenHash:  d.TokenHash,
		ExpiresAt:  d.ExpiresAt,
		AcceptedAt: d.AcceptedAt,
		IsDeleted:  d.IsDeleted,
		CreatedBy:  d.CreatedBy,
		UpdatedBy:  d.UpdatedBy,
		CreatedAt:  d.CreatedAt,
		UpdatedAt:  d.UpdatedAt,
	}
}

func toProjectDomain(e ProjectEntity) domain.Project {
	return domain.Project{
		Id:          e.Id,
		Key:         e.Key,
		Name:        e.Name,
		Description: e.Description,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toProjectEntity(d domain.Project) ProjectEntity {
	return ProjectEntity{
		Id:          d.Id,
		Key:         d.Key,
		Name:        d.Name,
		Description: d.Description,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toEnvironmentDomain(e EnvironmentEntity) domain.Environment {
	return domain.Environment{
		Id:          e.Id,
		ProjectId:   e.ProjectId,
		Key:         e.Key,
		Name:        e.Name,
		Description: e.Description,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toEnvironmentEntity(d domain.Environment) EnvironmentEntity {
	return EnvironmentEntity{
		Id:          d.Id,
		ProjectId:   d.ProjectId,
		Key:         d.Key,
		Name:        d.Name,
		Description: d.Description,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toFlagDomain(e FlagEntity) domain.Flag {
	return domain.Flag{
		Id:              e.Id,
		EnvironmentId:   e.EnvironmentId,
		Key:             e.Key,
		Name:            e.Name,
		Description:     e.Description,
		Type:            e.Type,
		Enabled:         e.Enabled,
		Expression:      e.Expression,
		Value:           e.Value,
		StartsAt:        e.StartsAt,
		EndsAt:          e.EndsAt,
		LastEvaluatedAt: e.LastEvaluatedAt,
		Version:         e.Version,
		IsDeleted:       e.IsDeleted,
		CreatedBy:       e.CreatedBy,
		UpdatedBy:       e.UpdatedBy,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func toFlagEntity(d domain.Flag) FlagEntity {
	return FlagEntity{
		Id:              d.Id,
		EnvironmentId:   d.EnvironmentId,
		Key:             d.Key,
		Name:            d.Name,
		Description:     d.Description,
		Type:            d.Type,
		Enabled:         d.Enabled,
		Expression:      d.Expression,
		Value:           d.Value,
		StartsAt:        d.StartsAt,
		EndsAt:          d.EndsAt,
		LastEvaluatedAt: d.LastEvaluatedAt,
		Version:         d.Version,
		IsDeleted:       d.IsDeleted,
		CreatedBy:       d.CreatedBy,
		UpdatedBy:       d.UpdatedBy,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

func toFlagVersionDomain(e FlagVersionEntity) domain.FlagVersion {
	return domain.FlagVersion{
		Id:        e.Id,
		FlagId:    e.FlagId,
		Version:   e.Version,
		Snapshot:  e.Snapshot,
		CreatedBy: e.CreatedBy,
		CreatedAt: e.CreatedAt,
	}
}

func toFlagVersionEntity(d domain.FlagVersion) FlagVersionEntity {
	return FlagVersionEntity{
		Id:        d.Id,
		FlagId:    d.FlagId,
		Version:   d.Version,
		Snapshot:  d.Snapshot,
		CreatedBy: d.CreatedBy,
		CreatedAt: d.CreatedAt,
	}
}

func toRolloutStrategyDomain(e RolloutStrategyEntity) domain.RolloutStrategy {
	return domain.RolloutStrategy{
		Id:        e.Id,
		FlagId:    e.FlagId,
		Type:      e.Type,
		Config:    e.Config,
		CreatedBy: e.CreatedBy,
		UpdatedBy: e.UpdatedBy,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toRolloutStrategyEntity(d domain.RolloutStrategy) RolloutStrategyEntity {
	return RolloutStrategyEntity{
		Id:        d.Id,
		FlagId:    d.FlagId,
		Type:      d.Type,
		Config:    d.Config,
		CreatedBy: d.CreatedBy,
		UpdatedBy: d.UpdatedBy,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func toUserApiKeyDomain(e UserApiKeyEntity) domain.UserApiKey {
	return domain.UserApiKey{
		Id:         e.Id,
		UserId:     e.UserId,
		Name:       e.Name,
		KeyHash:    e.KeyHash,
		KeyPrefix:  e.KeyPrefix,
		LastUsedAt: e.LastUsedAt,
		ExpiresAt:  e.ExpiresAt,
		IsDeleted:  e.IsDeleted,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
	}
}

func toUserApiKeyEntity(d domain.UserApiKey) UserApiKeyEntity {
	return UserApiKeyEntity{
		Id:         d.Id,
		UserId:     d.UserId,
		Name:       d.Name,
		KeyHash:    d.KeyHash,
		KeyPrefix:  d.KeyPrefix,
		LastUsedAt: d.LastUsedAt,
		ExpiresAt:  d.ExpiresAt,
		IsDeleted:  d.IsDeleted,
		CreatedAt:  d.CreatedAt,
		UpdatedAt:  d.UpdatedAt,
	}
}

func toApiKeyDomain(e ApiKeyEntity) domain.ApiKey {
	return domain.ApiKey{
		Id:         e.Id,
		Name:       e.Name,
		KeyHash:    e.KeyHash,
		KeyPrefix:  e.KeyPrefix,
		ProjectId:  e.ProjectId,
		LastUsedAt: e.LastUsedAt,
		ExpiresAt:  e.ExpiresAt,
		IsDeleted:  e.IsDeleted,
		CreatedBy:  e.CreatedBy,
		UpdatedBy:  e.UpdatedBy,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
	}
}

func toApiKeyEntity(d domain.ApiKey) ApiKeyEntity {
	return ApiKeyEntity{
		Id:         d.Id,
		Name:       d.Name,
		KeyHash:    d.KeyHash,
		KeyPrefix:  d.KeyPrefix,
		ProjectId:  d.ProjectId,
		LastUsedAt: d.LastUsedAt,
		ExpiresAt:  d.ExpiresAt,
		IsDeleted:  d.IsDeleted,
		CreatedBy:  d.CreatedBy,
		UpdatedBy:  d.UpdatedBy,
		CreatedAt:  d.CreatedAt,
		UpdatedAt:  d.UpdatedAt,
	}
}

func toApiKeyScopeDomain(e ApiKeyScopeEntity) domain.ApiKeyScope {
	return domain.ApiKeyScope{
		Id:           e.Id,
		ApiKeyId:     e.ApiKeyId,
		PermissionId: e.PermissionId,
		IsDeleted:    e.IsDeleted,
		CreatedBy:    e.CreatedBy,
		CreatedAt:    e.CreatedAt,
	}
}

func toApiKeyScopeEntity(d domain.ApiKeyScope) ApiKeyScopeEntity {
	return ApiKeyScopeEntity{
		Id:           d.Id,
		ApiKeyId:     d.ApiKeyId,
		PermissionId: d.PermissionId,
		IsDeleted:    d.IsDeleted,
		CreatedBy:    d.CreatedBy,
		CreatedAt:    d.CreatedAt,
	}
}

func toGrantDomain(p GrantProjection) domain.Grant {
	return domain.Grant{
		SubjectType: p.SubjectType,
		SubjectId:   p.SubjectId,
		Role:        p.Role,
		Permission:  p.Permission,
		Effect:      p.Effect,
		Override:    p.Override,
	}
}

func toPendingInvitationDomain(p PendingInvitationProjection) domain.PendingInvitation {
	return domain.PendingInvitation{
		Id:        p.Id,
		ProjectId: p.ProjectId,
		Project:   p.Project,
		Email:     p.Email,
		Role:      p.Role,
		InvitedBy: p.InvitedBy,
		ExpiresAt: p.ExpiresAt,
		CreatedAt: p.CreatedAt,
	}
}

func toMemberDomain(p MemberProjection) domain.Member {
	environments := make([]domain.MemberEnvironment, 0, len(p.Environments))
	for _, e := range p.Environments {
		environments = append(environments, domain.MemberEnvironment{EnvironmentId: e.EnvironmentId, Role: e.Role, Overrides: toPermissionOverridesDomain(e.Overrides)})
	}
	return domain.Member{
		UserId:       p.UserId,
		Name:         p.Name,
		Email:        p.Email,
		Image:        p.Image,
		Role:         p.Role,
		Overrides:    toPermissionOverridesDomain(p.Overrides),
		Environments: environments,
		JoinedAt:     p.JoinedAt,
	}
}

func toPermissionOverridesDomain(p []PermissionOverrideProjection) []domain.PermissionOverride {
	overrides := make([]domain.PermissionOverride, 0, len(p))
	for _, o := range p {
		overrides = append(overrides, domain.PermissionOverride{PermissionId: o.PermissionId, Permission: o.Permission, Effect: o.Effect})
	}
	return overrides
}

func toScopedApiKeyDomain(p ScopedApiKeyProjection) domain.ScopedApiKey {
	scopes := make([]domain.Scope, 0, len(p.Scopes))
	for _, s := range p.Scopes {
		scopes = append(scopes, domain.Scope{PermissionId: s.PermissionId, Permission: s.Permission})
	}
	return domain.ScopedApiKey{
		Id:         p.Id,
		ProjectId:  p.ProjectId,
		Name:       p.Name,
		KeyPrefix:  p.KeyPrefix,
		Scopes:     scopes,
		CreatedBy:  p.CreatedBy,
		LastUsedAt: p.LastUsedAt,
		ExpiresAt:  p.ExpiresAt,
		CreatedAt:  p.CreatedAt,
	}
}
