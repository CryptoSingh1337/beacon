package postgres

import (
	"encoding/json"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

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
		IsDeleted:       e.IsDeleted,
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
		IsDeleted:       d.IsDeleted,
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

func toUserTotpDomain(e UserTotpEntity) domain.UserTotp {
	return domain.UserTotp{
		Id:           e.Id,
		UserId:       e.UserId,
		Secret:       e.Secret,
		EnabledAt:    e.EnabledAt,
		LastUsedStep: e.LastUsedStep,
		IsDeleted:    e.IsDeleted,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

func toUserTotpEntity(d domain.UserTotp) UserTotpEntity {
	return UserTotpEntity{
		Id:           d.Id,
		UserId:       d.UserId,
		Secret:       d.Secret,
		EnabledAt:    d.EnabledAt,
		LastUsedStep: d.LastUsedStep,
		IsDeleted:    d.IsDeleted,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}

func toActionDomain(e ActionEntity) domain.Action {
	return domain.Action{
		Id:          e.Id,
		Name:        e.Name,
		Description: e.Description,
		IsDeleted:   e.IsDeleted,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toActionEntity(d domain.Action) ActionEntity {
	return ActionEntity{
		Id:          d.Id,
		Name:        d.Name,
		Description: d.Description,
		IsDeleted:   d.IsDeleted,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toPolicyDocumentDomain(e PolicyDocumentEntity) domain.PolicyDocument {
	statements := make([]domain.Statement, 0, len(e.Statements))
	for _, s := range e.Statements {
		statements = append(statements, domain.Statement{Effect: s.Effect, Actions: s.Actions, Resources: s.Resources})
	}
	return domain.PolicyDocument{Schema: e.Schema, Statements: statements}
}

func toPolicyDocumentEntity(d domain.PolicyDocument) PolicyDocumentEntity {
	statements := make([]StatementEntity, 0, len(d.Statements))
	for _, s := range d.Statements {
		statements = append(statements, StatementEntity{Effect: s.Effect, Actions: s.Actions, Resources: s.Resources})
	}
	return PolicyDocumentEntity{Schema: d.Schema, Statements: statements}
}

func toOptionalPolicyDocumentDomain(e *PolicyDocumentEntity) *domain.PolicyDocument {
	if e == nil {
		return nil
	}
	d := toPolicyDocumentDomain(*e)
	return &d
}

func toOptionalPolicyDocumentEntity(d *domain.PolicyDocument) *PolicyDocumentEntity {
	if d == nil {
		return nil
	}
	e := toPolicyDocumentEntity(*d)
	return &e
}

func toPolicyDomain(e PolicyEntity) domain.Policy {
	return domain.Policy{
		Id:          e.Id,
		ProjectId:   e.ProjectId,
		Name:        e.Name,
		Description: e.Description,
		Document:    toPolicyDocumentDomain(e.Document),
		Version:     e.Version,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toPolicyEntity(d domain.Policy) PolicyEntity {
	return PolicyEntity{
		Id:          d.Id,
		ProjectId:   d.ProjectId,
		Name:        d.Name,
		Description: d.Description,
		Document:    toPolicyDocumentEntity(d.Document),
		Version:     d.Version,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toRoleDomain(e RoleEntity) domain.Role {
	return domain.Role{
		Id:          e.Id,
		ProjectId:   e.ProjectId,
		Name:        e.Name,
		Description: e.Description,
		Version:     e.Version,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toRoleEntity(d domain.Role) RoleEntity {
	return RoleEntity{
		Id:          d.Id,
		ProjectId:   d.ProjectId,
		Name:        d.Name,
		Description: d.Description,
		Version:     d.Version,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toRolePolicyDomain(e RolePolicyEntity) domain.RolePolicy {
	return domain.RolePolicy{
		Id:        e.Id,
		RoleId:    e.RoleId,
		PolicyId:  e.PolicyId,
		IsDeleted: e.IsDeleted,
		CreatedBy: e.CreatedBy,
		UpdatedBy: e.UpdatedBy,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toRolePolicyEntity(d domain.RolePolicy) RolePolicyEntity {
	return RolePolicyEntity{
		Id:        d.Id,
		RoleId:    d.RoleId,
		PolicyId:  d.PolicyId,
		IsDeleted: d.IsDeleted,
		CreatedBy: d.CreatedBy,
		UpdatedBy: d.UpdatedBy,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func toProjectMemberDomain(e ProjectMemberEntity) domain.ProjectMember {
	return domain.ProjectMember{
		Id:        e.Id,
		ProjectId: e.ProjectId,
		UserId:    e.UserId,
		Policy:    toOptionalPolicyDocumentDomain(e.Policy),
		Version:   e.Version,
		IsDeleted: e.IsDeleted,
		CreatedBy: e.CreatedBy,
		UpdatedBy: e.UpdatedBy,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toProjectMemberEntity(d domain.ProjectMember) ProjectMemberEntity {
	return ProjectMemberEntity{
		Id:        d.Id,
		ProjectId: d.ProjectId,
		UserId:    d.UserId,
		Policy:    toOptionalPolicyDocumentEntity(d.Policy),
		Version:   d.Version,
		IsDeleted: d.IsDeleted,
		CreatedBy: d.CreatedBy,
		UpdatedBy: d.UpdatedBy,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func toMemberRoleDomain(e MemberRoleEntity) domain.MemberRole {
	return domain.MemberRole{
		Id:        e.Id,
		MemberId:  e.MemberId,
		RoleId:    e.RoleId,
		IsDeleted: e.IsDeleted,
		CreatedBy: e.CreatedBy,
		UpdatedBy: e.UpdatedBy,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toMemberRoleEntity(d domain.MemberRole) MemberRoleEntity {
	return MemberRoleEntity{
		Id:        d.Id,
		MemberId:  d.MemberId,
		RoleId:    d.RoleId,
		IsDeleted: d.IsDeleted,
		CreatedBy: d.CreatedBy,
		UpdatedBy: d.UpdatedBy,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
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
		Id:             e.Id,
		Key:            e.Key,
		Name:           e.Name,
		Description:    e.Description,
		OrganizationId: e.OrganizationId,
		IsDeleted:      e.IsDeleted,
		CreatedBy:      e.CreatedBy,
		UpdatedBy:      e.UpdatedBy,
		CreatedAt:      e.CreatedAt,
		UpdatedAt:      e.UpdatedAt,
	}
}

func toProjectEntity(d domain.Project) ProjectEntity {
	return ProjectEntity{
		Id:             d.Id,
		Key:            d.Key,
		Name:           d.Name,
		Description:    d.Description,
		OrganizationId: d.OrganizationId,
		IsDeleted:      d.IsDeleted,
		CreatedBy:      d.CreatedBy,
		UpdatedBy:      d.UpdatedBy,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}
}

func toEnvironmentDomain(e EnvironmentEntity) domain.Environment {
	return domain.Environment{
		Id:          e.Id,
		ProjectId:   e.ProjectId,
		Key:         e.Key,
		Name:        e.Name,
		Description: e.Description,
		Protected:   e.Protected,
		Version:     e.Version,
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
		Protected:   d.Protected,
		Version:     d.Version,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toChangeRequestDomain(e ChangeRequestEntity) domain.ChangeRequest {
	return domain.ChangeRequest{
		Id:            e.Id,
		ProjectId:     e.ProjectId,
		EnvironmentId: e.EnvironmentId,
		Type:          e.Type,
		Status:        e.Status,
		TargetName:    e.TargetName,
		Change:        toChangeRequestChangeDomain(e.Change),
		IsDeleted:     e.IsDeleted,
		CreatedBy:     e.CreatedBy,
		UpdatedBy:     e.UpdatedBy,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}

func toChangeRequestEntity(d domain.ChangeRequest) ChangeRequestEntity {
	return ChangeRequestEntity{
		Id:            d.Id,
		ProjectId:     d.ProjectId,
		EnvironmentId: d.EnvironmentId,
		Type:          d.Type,
		Status:        d.Status,
		TargetName:    d.TargetName,
		Change:        toChangeRequestChangeEntity(d.Change),
		IsDeleted:     d.IsDeleted,
		CreatedBy:     d.CreatedBy,
		UpdatedBy:     d.UpdatedBy,
		CreatedAt:     d.CreatedAt,
		UpdatedAt:     d.UpdatedAt,
	}
}

func toChangeRequestChangeDomain(e ChangeRequestChangeEntity) domain.ChangeRequestChange {
	change := domain.ChangeRequestChange{
		Schema:              e.Schema,
		FlagId:              e.FlagId,
		SegmentId:           e.SegmentId,
		Version:             e.Version,
		RestoreVersion:      e.RestoreVersion,
		SourceEnvironmentId: e.SourceEnvironmentId,
		Key:                 e.Key,
		Name:                e.Name,
		Description:         e.Description,
		Type:                e.Type,
		Enabled:             e.Enabled,
		Tags:                e.Tags,
		Temporary:           e.Temporary,
		Rollout:             toFlagRolloutDomain(e.Rollout),
		StartsAt:            utc(e.StartsAt),
		EndsAt:              utc(e.EndsAt),
		Expression:          e.Expression,
	}
	if e.Rules != nil {
		change.Rules = toFlagRulesDomain(e.Rules)
	}
	for _, flag := range e.Flags {
		change.Flags = append(change.Flags, domain.ChangeRequestFlag{Id: flag.Id, Key: flag.Key, Version: flag.Version, TargetVersion: flag.TargetVersion})
	}
	if e.Before != nil {
		change.Before = &domain.FlagPatch{Enabled: e.Before.Enabled, Tags: e.Before.Tags, Temporary: e.Before.Temporary}
	}
	return change
}

func toChangeRequestChangeEntity(d domain.ChangeRequestChange) ChangeRequestChangeEntity {
	change := ChangeRequestChangeEntity{
		Schema:              d.Schema,
		FlagId:              d.FlagId,
		SegmentId:           d.SegmentId,
		Version:             d.Version,
		RestoreVersion:      d.RestoreVersion,
		SourceEnvironmentId: d.SourceEnvironmentId,
		Key:                 d.Key,
		Name:                d.Name,
		Description:         d.Description,
		Type:                d.Type,
		Enabled:             d.Enabled,
		Tags:                d.Tags,
		Temporary:           d.Temporary,
		Rollout:             toFlagRolloutEntity(d.Rollout),
		StartsAt:            utc(d.StartsAt),
		EndsAt:              utc(d.EndsAt),
		Expression:          d.Expression,
	}
	if d.Rules != nil {
		change.Rules = toFlagRulesEntity(d.Rules)
	}
	for _, flag := range d.Flags {
		change.Flags = append(change.Flags, ChangeRequestFlagEntity{Id: flag.Id, Key: flag.Key, Version: flag.Version, TargetVersion: flag.TargetVersion})
	}
	if d.Before != nil {
		change.Before = &FlagPatchEntity{Enabled: d.Before.Enabled, Tags: d.Before.Tags, Temporary: d.Before.Temporary}
	}
	return change
}

func toChangeRequestWithActorsDomain(p ChangeRequestWithActorsProjection) domain.ChangeRequestWithActors {
	request := domain.ChangeRequestWithActors{
		ChangeRequest: toChangeRequestDomain(p.ChangeRequestEntity),
		Author:        domain.AuditActor{UserId: p.CreatedBy, Name: p.AuthorName, Email: p.AuthorEmail, Image: p.AuthorImage},
	}
	if p.UpdatedBy != nil {
		request.Resolver = &domain.AuditActor{UserId: *p.UpdatedBy, Name: *p.ResolverName, Email: *p.ResolverEmail, Image: *p.ResolverImage}
	}
	return request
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
		Tags:            e.Tags,
		Temporary:       e.Temporary,
		Rules:           toFlagRulesDomain(e.Rules),
		Rollout:         toFlagRolloutDomain(e.Rollout),
		SegmentKeys:     e.SegmentKeys,
		AttributePaths:  e.AttributePaths,
		StartsAt:        e.StartsAt,
		EndsAt:          e.EndsAt,
		ArchivedAt:      e.ArchivedAt,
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
		Tags:            append([]string{}, d.Tags...),
		Temporary:       d.Temporary,
		Rules:           toFlagRulesEntity(d.Rules),
		Rollout:         toFlagRolloutEntity(d.Rollout),
		SegmentKeys:     append([]string{}, d.SegmentKeys...),
		AttributePaths:  append([]string{}, d.AttributePaths...),
		StartsAt:        d.StartsAt,
		EndsAt:          d.EndsAt,
		ArchivedAt:      d.ArchivedAt,
		LastEvaluatedAt: d.LastEvaluatedAt,
		Version:         d.Version,
		IsDeleted:       d.IsDeleted,
		CreatedBy:       d.CreatedBy,
		UpdatedBy:       d.UpdatedBy,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

func toContextAttributeDomain(e ContextAttributeEntity) domain.ContextAttribute {
	return domain.ContextAttribute{
		Id:            e.Id,
		ProjectId:     e.ProjectId,
		Path:          e.Path,
		Type:          e.Type,
		Description:   e.Description,
		AllowedValues: e.AllowedValues,
		Identifier:    e.Identifier,
		Version:       e.Version,
		IsDeleted:     e.IsDeleted,
		CreatedBy:     e.CreatedBy,
		UpdatedBy:     e.UpdatedBy,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}

func toContextAttributeEntity(d domain.ContextAttribute) ContextAttributeEntity {
	return ContextAttributeEntity{
		Id:            d.Id,
		ProjectId:     d.ProjectId,
		Path:          d.Path,
		Type:          d.Type,
		Description:   d.Description,
		AllowedValues: d.AllowedValues,
		Identifier:    d.Identifier,
		Version:       d.Version,
		IsDeleted:     d.IsDeleted,
		CreatedBy:     d.CreatedBy,
		UpdatedBy:     d.UpdatedBy,
		CreatedAt:     d.CreatedAt,
		UpdatedAt:     d.UpdatedAt,
	}
}

func toFlagRulesDomain(e []FlagRuleEntity) []domain.FlagRule {
	rules := make([]domain.FlagRule, 0, len(e))
	for _, r := range e {
		rules = append(rules, domain.FlagRule{Id: r.Id, Expression: r.Expression, Value: string(r.Value)})
	}
	return rules
}

func toFlagRulesEntity(d []domain.FlagRule) []FlagRuleEntity {
	rules := make([]FlagRuleEntity, 0, len(d))
	for _, r := range d {
		rules = append(rules, FlagRuleEntity{Id: r.Id, Expression: r.Expression, Value: json.RawMessage(r.Value)})
	}
	return rules
}

func toFlagVersionDomain(e FlagVersionEntity) domain.FlagVersion {
	return domain.FlagVersion{
		Id:        e.Id,
		FlagId:    e.FlagId,
		Version:   e.Version,
		Snapshot:  toFlagSnapshotDomain(e.Snapshot),
		CreatedBy: e.CreatedBy,
		CreatedAt: e.CreatedAt,
	}
}

func toFlagVersionEntity(d domain.FlagVersion) FlagVersionEntity {
	return FlagVersionEntity{
		Id:        d.Id,
		FlagId:    d.FlagId,
		Version:   d.Version,
		Snapshot:  toFlagSnapshotEntity(d.Snapshot),
		CreatedBy: d.CreatedBy,
		CreatedAt: d.CreatedAt,
	}
}

func toFlagSnapshotDomain(e FlagSnapshotEntity) domain.FlagSnapshot {
	return domain.FlagSnapshot{
		Schema:      e.Schema,
		Name:        e.Name,
		Description: e.Description,
		Rules:       toFlagRulesDomain(e.Rules),
		Rollout:     toFlagRolloutDomain(e.Rollout),
		StartsAt:    e.StartsAt.UTC(),
		EndsAt:      utc(e.EndsAt),
	}
}

func toFlagSnapshotEntity(d domain.FlagSnapshot) FlagSnapshotEntity {
	return FlagSnapshotEntity{
		Schema:      d.Schema,
		Name:        d.Name,
		Description: d.Description,
		Rules:       toFlagRulesEntity(d.Rules),
		Rollout:     toFlagRolloutEntity(d.Rollout),
		StartsAt:    d.StartsAt.UTC(),
		EndsAt:      utc(d.EndsAt),
	}
}

func toFlagVersionWithAuthorDomain(p FlagVersionWithAuthorProjection) domain.FlagVersionWithAuthor {
	return domain.FlagVersionWithAuthor{
		Version:   p.Version,
		Snapshot:  toFlagSnapshotDomain(p.Snapshot),
		CreatedBy: p.CreatedBy,
		CreatedAt: p.CreatedAt,
	}
}

func toRolloutConfigDomain(e RolloutConfigEntity) domain.RolloutConfig {
	var steps []domain.RolloutStep
	for _, s := range e.Steps {
		steps = append(steps, domain.RolloutStep{AfterMinutes: s.AfterMinutes, Percentage: s.Percentage})
	}
	return domain.RolloutConfig{Schema: e.Schema, Attribute: e.Attribute, Percentage: e.Percentage, Steps: steps}
}

func toRolloutConfigEntity(d domain.RolloutConfig) RolloutConfigEntity {
	var steps []RolloutStepEntity
	for _, s := range d.Steps {
		steps = append(steps, RolloutStepEntity{AfterMinutes: s.AfterMinutes, Percentage: s.Percentage})
	}
	return RolloutConfigEntity{Schema: d.Schema, Attribute: d.Attribute, Percentage: d.Percentage, Steps: steps}
}

func toFlagRolloutDomain(e *FlagRolloutEntity) *domain.FlagRollout {
	if e == nil {
		return nil
	}
	return &domain.FlagRollout{Type: e.Type, Config: toRolloutConfigDomain(e.Config), StartsAt: utc(e.StartsAt)}
}

func toFlagRolloutEntity(d *domain.FlagRollout) *FlagRolloutEntity {
	if d == nil {
		return nil
	}
	return &FlagRolloutEntity{Type: d.Type, Config: toRolloutConfigEntity(d.Config), StartsAt: utc(d.StartsAt)}
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	converted := t.UTC()
	return &converted
}

func toRolloutStrategyDomain(e RolloutStrategyEntity) domain.RolloutStrategy {
	return domain.RolloutStrategy{
		Id:          e.Id,
		ProjectId:   e.ProjectId,
		Name:        e.Name,
		Description: e.Description,
		Type:        e.Type,
		Config:      toRolloutConfigDomain(e.Config),
		Version:     e.Version,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toRolloutStrategyEntity(d domain.RolloutStrategy) RolloutStrategyEntity {
	return RolloutStrategyEntity{
		Id:          d.Id,
		ProjectId:   d.ProjectId,
		Name:        d.Name,
		Description: d.Description,
		Type:        d.Type,
		Config:      toRolloutConfigEntity(d.Config),
		Version:     d.Version,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func toSegmentDomain(e SegmentEntity) domain.Segment {
	return domain.Segment{
		Id:          e.Id,
		ProjectId:   e.ProjectId,
		Key:         e.Key,
		Name:        e.Name,
		Description: e.Description,
		Expression:  e.Expression,
		Version:     e.Version,
		IsDeleted:   e.IsDeleted,
		CreatedBy:   e.CreatedBy,
		UpdatedBy:   e.UpdatedBy,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toSegmentEntity(d domain.Segment) SegmentEntity {
	return SegmentEntity{
		Id:          d.Id,
		ProjectId:   d.ProjectId,
		Key:         d.Key,
		Name:        d.Name,
		Description: d.Description,
		Expression:  d.Expression,
		Version:     d.Version,
		IsDeleted:   d.IsDeleted,
		CreatedBy:   d.CreatedBy,
		UpdatedBy:   d.UpdatedBy,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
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
		Id:        e.Id,
		ApiKeyId:  e.ApiKeyId,
		ActionId:  e.ActionId,
		IsDeleted: e.IsDeleted,
		CreatedBy: e.CreatedBy,
		CreatedAt: e.CreatedAt,
	}
}

func toApiKeyScopeEntity(d domain.ApiKeyScope) ApiKeyScopeEntity {
	return ApiKeyScopeEntity{
		Id:        d.Id,
		ApiKeyId:  d.ApiKeyId,
		ActionId:  d.ActionId,
		IsDeleted: d.IsDeleted,
		CreatedBy: d.CreatedBy,
		CreatedAt: d.CreatedAt,
	}
}

func toAccessDomain(p AccessProjection) domain.Access {
	documents := make([]domain.PolicyDocument, 0, len(p.Documents)+1)
	for _, document := range p.Documents {
		documents = append(documents, toPolicyDocumentDomain(document))
	}
	if p.Policy != nil {
		documents = append(documents, toPolicyDocumentDomain(*p.Policy))
	}
	return domain.Access{ProjectId: p.ProjectId, ProjectKey: p.ProjectKey, Owner: p.Owner, Roles: p.Roles, Documents: documents}
}

func toTargetDomain(p TargetProjection) domain.Target {
	target := domain.Target{
		Project: domain.Project{
			Id:             p.ProjectId,
			Key:            p.ProjectKey,
			Name:           p.ProjectName,
			Description:    p.ProjectDescription,
			OrganizationId: p.OrganizationId,
			CreatedBy:      p.ProjectCreatedBy,
			UpdatedBy:      p.ProjectUpdatedBy,
			CreatedAt:      p.ProjectCreatedAt,
			UpdatedAt:      p.ProjectUpdatedAt,
		},
		Access: toAccessDomain(p.AccessProjection),
	}
	if p.EnvironmentId != nil {
		target.Environment = &domain.Environment{
			Id:          *p.EnvironmentId,
			ProjectId:   p.ProjectId,
			Key:         *p.EnvironmentKey,
			Name:        *p.EnvironmentName,
			Description: p.EnvironmentDescription,
			Protected:   *p.EnvironmentProtected,
			Version:     *p.EnvironmentVersion,
			CreatedBy:   *p.EnvironmentCreatedBy,
			UpdatedBy:   p.EnvironmentUpdatedBy,
			CreatedAt:   *p.EnvironmentCreatedAt,
			UpdatedAt:   p.EnvironmentUpdatedAt,
		}
	}
	return target
}

func toPendingInvitationDomain(p PendingInvitationProjection) domain.PendingInvitation {
	return domain.PendingInvitation{
		Id:        p.Id,
		ProjectId: p.ProjectId,
		Project:   p.Project,
		Email:     p.Email,
		RoleId:    p.RoleId,
		Role:      p.Role,
		InvitedBy: p.InvitedBy,
		ExpiresAt: p.ExpiresAt,
		CreatedAt: p.CreatedAt,
	}
}

func toMemberDomain(p MemberProjection) domain.Member {
	roles := make([]domain.RoleRef, 0, len(p.Roles))
	for _, role := range p.Roles {
		roles = append(roles, domain.RoleRef{Id: role.Id, Name: role.Name})
	}
	return domain.Member{
		UserId:   p.UserId,
		Name:     p.Name,
		Email:    p.Email,
		Image:    p.Image,
		Roles:    roles,
		Policy:   toOptionalPolicyDocumentDomain(p.Policy),
		Version:  p.Version,
		JoinedAt: p.JoinedAt,
	}
}

func toRoleWithPoliciesDomain(p RoleWithPoliciesProjection) domain.RoleWithPolicies {
	policies := make([]domain.PolicyRef, 0, len(p.Policies))
	for _, policy := range p.Policies {
		policies = append(policies, domain.PolicyRef{Id: policy.Id, Name: policy.Name})
	}
	return domain.RoleWithPolicies{
		Id:          p.Id,
		ProjectId:   p.ProjectId,
		Name:        p.Name,
		Description: p.Description,
		Policies:    policies,
		Version:     p.Version,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toScopedApiKeyDomain(p ScopedApiKeyProjection) domain.ScopedApiKey {
	scopes := make([]domain.Scope, 0, len(p.Scopes))
	for _, s := range p.Scopes {
		scopes = append(scopes, domain.Scope{ActionId: s.ActionId, Action: s.Action})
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

func toAuthenticatedApiKeyDomain(p AuthenticatedApiKeyProjection) domain.AuthenticatedApiKey {
	return domain.AuthenticatedApiKey{
		Id:         p.Id,
		Name:       p.Name,
		ProjectId:  p.ProjectId,
		ProjectKey: p.ProjectKey,
		Scopes:     p.Scopes,
		CreatedBy:  p.CreatedBy,
		LastUsedAt: p.LastUsedAt,
		ExpiresAt:  p.ExpiresAt,
		IsDeleted:  p.IsDeleted,
	}
}

func toOrganizationDomain(e OrganizationEntity) domain.Organization {
	return domain.Organization{
		Id:        e.Id,
		Key:       e.Key,
		Name:      e.Name,
		IsDeleted: e.IsDeleted,
		CreatedBy: e.CreatedBy,
		UpdatedBy: e.UpdatedBy,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toOrganizationEntity(d domain.Organization) OrganizationEntity {
	return OrganizationEntity{
		Id:        d.Id,
		Key:       d.Key,
		Name:      d.Name,
		IsDeleted: d.IsDeleted,
		CreatedBy: d.CreatedBy,
		UpdatedBy: d.UpdatedBy,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func toOrganizationMemberDomain(e OrganizationMemberEntity) domain.OrganizationMember {
	return domain.OrganizationMember{
		Id:             e.Id,
		OrganizationId: e.OrganizationId,
		UserId:         e.UserId,
		Role:           e.Role,
		IsDeleted:      e.IsDeleted,
		CreatedBy:      e.CreatedBy,
		UpdatedBy:      e.UpdatedBy,
		CreatedAt:      e.CreatedAt,
		UpdatedAt:      e.UpdatedAt,
	}
}

func toOrganizationMemberEntity(d domain.OrganizationMember) OrganizationMemberEntity {
	return OrganizationMemberEntity{
		Id:             d.Id,
		OrganizationId: d.OrganizationId,
		UserId:         d.UserId,
		Role:           d.Role,
		IsDeleted:      d.IsDeleted,
		CreatedBy:      d.CreatedBy,
		UpdatedBy:      d.UpdatedBy,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}
}

func toOrganizationInvitationDomain(e OrganizationInvitationEntity) domain.OrganizationInvitation {
	return domain.OrganizationInvitation{
		Id:             e.Id,
		OrganizationId: e.OrganizationId,
		Email:          e.Email,
		Role:           e.Role,
		TokenHash:      e.TokenHash,
		ExpiresAt:      e.ExpiresAt,
		AcceptedAt:     e.AcceptedAt,
		IsDeleted:      e.IsDeleted,
		CreatedBy:      e.CreatedBy,
		UpdatedBy:      e.UpdatedBy,
		CreatedAt:      e.CreatedAt,
		UpdatedAt:      e.UpdatedAt,
	}
}

func toOrganizationInvitationEntity(d domain.OrganizationInvitation) OrganizationInvitationEntity {
	return OrganizationInvitationEntity{
		Id:             d.Id,
		OrganizationId: d.OrganizationId,
		Email:          d.Email,
		Role:           d.Role,
		TokenHash:      d.TokenHash,
		ExpiresAt:      d.ExpiresAt,
		AcceptedAt:     d.AcceptedAt,
		IsDeleted:      d.IsDeleted,
		CreatedBy:      d.CreatedBy,
		UpdatedBy:      d.UpdatedBy,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}
}

func toOrganizationWithRoleDomain(p OrganizationWithRoleProjection) domain.OrganizationWithRole {
	return domain.OrganizationWithRole{
		Id:        p.Id,
		Key:       p.Key,
		Name:      p.Name,
		Role:      p.Role,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func toOrganizationWithCountsDomain(p OrganizationWithCountsProjection) domain.OrganizationWithCounts {
	return domain.OrganizationWithCounts{
		Id:           p.Id,
		Key:          p.Key,
		Name:         p.Name,
		MemberCount:  p.MemberCount,
		ProjectCount: p.ProjectCount,
	}
}

func toOrganizationMemberWithUserDomain(p OrganizationMemberWithUserProjection) domain.OrganizationMemberWithUser {
	return domain.OrganizationMemberWithUser{
		UserId:   p.UserId,
		Name:     p.Name,
		Email:    p.Email,
		Image:    p.Image,
		Role:     p.Role,
		JoinedAt: p.JoinedAt,
	}
}

func toPendingOrganizationInvitationDomain(p PendingOrganizationInvitationProjection) domain.PendingOrganizationInvitation {
	return domain.PendingOrganizationInvitation{
		Id:             p.Id,
		OrganizationId: p.OrganizationId,
		Organization:   p.Organization,
		Email:          p.Email,
		Role:           p.Role,
		InvitedBy:      p.InvitedBy,
		ExpiresAt:      p.ExpiresAt,
		CreatedAt:      p.CreatedAt,
	}
}

func toAuditEventEntity(d domain.AuditEvent) AuditEventEntity {
	e := AuditEventEntity{
		Id:             d.Id,
		OrganizationId: d.OrganizationId,
		ProjectId:      d.ProjectId,
		EnvironmentId:  d.EnvironmentId,
		Type:           d.Type,
		TargetId:       d.TargetId,
		TargetName:     d.TargetName,
		ApiKeyId:       d.ApiKeyId,
		CreatedBy:      d.CreatedBy,
		CreatedAt:      d.CreatedAt,
	}
	if d.Mcp != nil {
		e.McpId = &d.Mcp.Id
		e.McpName = &d.Mcp.Name
	}
	return e
}

func toAuditEventWithActorDomain(p AuditEventWithActorProjection) domain.AuditEventWithActor {
	event := domain.AuditEventWithActor{
		Id:         p.Id,
		Type:       p.Type,
		TargetId:   p.TargetId,
		TargetName: p.TargetName,
		Actor: domain.AuditActor{
			UserId: p.ActorId,
			Name:   p.ActorName,
			Email:  p.ActorEmail,
			Image:  p.ActorImage,
		},
		CreatedAt: p.CreatedAt,
	}
	if p.ApiKeyId != nil {
		event.ApiKey = &domain.AuditApiKey{Id: *p.ApiKeyId, Name: *p.ApiKeyName}
	}
	if p.McpId != nil {
		event.Mcp = &domain.AuditMcp{Id: *p.McpId, Name: *p.McpName}
	}
	if p.EnvironmentId != nil {
		event.Environment = &domain.AuditEnvironment{Id: *p.EnvironmentId, Key: *p.EnvironmentKey, Name: *p.EnvironmentName}
	}
	return event
}

func toOAuthClientDomain(e OAuthClientEntity) domain.OAuthClient {
	return domain.OAuthClient{
		Id:                      e.Id,
		Key:                     e.Key,
		Name:                    e.Name,
		RedirectUris:            e.RedirectUris,
		TokenEndpointAuthMethod: e.TokenEndpointAuthMethod,
		SecretHash:              e.SecretHash,
		CreatedAt:               e.CreatedAt,
	}
}

func toOAuthClientEntity(d domain.OAuthClient) OAuthClientEntity {
	return OAuthClientEntity{
		Id:                      d.Id,
		Key:                     d.Key,
		Name:                    d.Name,
		RedirectUris:            append([]string{}, d.RedirectUris...),
		TokenEndpointAuthMethod: d.TokenEndpointAuthMethod,
		SecretHash:              d.SecretHash,
		CreatedAt:               d.CreatedAt,
	}
}

func toOAuthCodeDomain(e OAuthCodeEntity) domain.OAuthCode {
	return domain.OAuthCode{
		Id:            e.Id,
		CodeHash:      e.CodeHash,
		OAuthClientId: e.OAuthClientId,
		UserId:        e.UserId,
		RedirectUri:   e.RedirectUri,
		CodeChallenge: e.CodeChallenge,
		ExpiresAt:     e.ExpiresAt,
		UsedAt:        e.UsedAt,
		CreatedAt:     e.CreatedAt,
	}
}

func toOAuthCodeEntity(d domain.OAuthCode) OAuthCodeEntity {
	return OAuthCodeEntity{
		Id:            d.Id,
		CodeHash:      d.CodeHash,
		OAuthClientId: d.OAuthClientId,
		UserId:        d.UserId,
		RedirectUri:   d.RedirectUri,
		CodeChallenge: d.CodeChallenge,
		ExpiresAt:     d.ExpiresAt,
		UsedAt:        d.UsedAt,
		CreatedAt:     d.CreatedAt,
	}
}

func toOAuthGrantDomain(e OAuthGrantEntity) domain.OAuthGrant {
	return domain.OAuthGrant{
		Id:                    e.Id,
		UserId:                e.UserId,
		OAuthClientId:         e.OAuthClientId,
		RedirectUri:           e.RedirectUri,
		AccessTokenHash:       e.AccessTokenHash,
		AccessTokenExpiresAt:  e.AccessTokenExpiresAt,
		RefreshTokenHash:      e.RefreshTokenHash,
		RefreshTokenExpiresAt: e.RefreshTokenExpiresAt,
		LastUsedAt:            e.LastUsedAt,
		IsDeleted:             e.IsDeleted,
		CreatedAt:             e.CreatedAt,
		UpdatedAt:             e.UpdatedAt,
	}
}

func toOAuthGrantEntity(d domain.OAuthGrant) OAuthGrantEntity {
	return OAuthGrantEntity{
		Id:                    d.Id,
		UserId:                d.UserId,
		OAuthClientId:         d.OAuthClientId,
		RedirectUri:           d.RedirectUri,
		AccessTokenHash:       d.AccessTokenHash,
		AccessTokenExpiresAt:  d.AccessTokenExpiresAt,
		RefreshTokenHash:      d.RefreshTokenHash,
		RefreshTokenExpiresAt: d.RefreshTokenExpiresAt,
		LastUsedAt:            d.LastUsedAt,
		IsDeleted:             d.IsDeleted,
		CreatedAt:             d.CreatedAt,
		UpdatedAt:             d.UpdatedAt,
	}
}

func toOAuthGrantProjectionDomain(p OAuthGrantProjection) domain.OAuthGrant {
	grant := toOAuthGrantDomain(p.OAuthGrantEntity)
	grant.ClientKey = p.ClientKey
	grant.ClientName = p.ClientName
	return grant
}
