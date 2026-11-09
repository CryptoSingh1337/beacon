export const organizationsKey = ['organizations']

export function organizationMembersKey(organizationKey: string) {
  return ['organization-members', organizationKey]
}

export function organizationInvitationsKey(organizationKey: string) {
  return ['organization-invitations', organizationKey]
}

export const projectsKey = ['projects']

export const projectAccessKey = ['projects', 'access']

export function environmentsKey(projectKey: string) {
  return ['environments', projectKey]
}

export function flagsKey(projectKey: string, environmentId: number) {
  return ['flags', projectKey, environmentId]
}

export function flagListsKey(projectKey: string, environmentId: number) {
  return [...flagsKey(projectKey, environmentId), 'list']
}

export function flagListKey(projectKey: string, environmentId: number, filter: FlagFilter) {
  return [...flagListsKey(projectKey, environmentId), filter]
}

export function flagTagsKey(projectKey: string, environmentId: number) {
  return [...flagsKey(projectKey, environmentId), 'tags']
}

export function flagKey(projectKey: string, environmentId: number, flagId: number) {
  return [...flagsKey(projectKey, environmentId), flagId]
}

export function flagComparisonKey(projectKey: string, environmentId: number, sourceEnvironmentId: number, differs: boolean) {
  return [...flagsKey(projectKey, environmentId), 'compare', sourceEnvironmentId, differs]
}

export function environmentFlagVersionsKey(projectKey: string, environmentId: number) {
  return ['flag-versions', projectKey, environmentId]
}

export function flagVersionsKey(projectKey: string, environmentId: number, flagId: number) {
  return [...environmentFlagVersionsKey(projectKey, environmentId), flagId]
}

export function flagVersionKey(projectKey: string, environmentId: number, flagId: number, version: number) {
  return [...flagVersionsKey(projectKey, environmentId, flagId), version]
}

export function changeRequestsKey(projectKey: string) {
  return ['change-requests', projectKey]
}

export function changeRequestListKey(projectKey: string, status: ChangeRequestStatus) {
  return [...changeRequestsKey(projectKey), 'list', status]
}

export function pendingChangeRequestsKey(projectKey: string, environmentId: number) {
  return [...changeRequestsKey(projectKey), 'pending', environmentId]
}

export function changeRequestKey(projectKey: string, changeRequestId: number) {
  return [...changeRequestsKey(projectKey), changeRequestId]
}

export function attributesKey(projectKey: string) {
  return ['attributes', projectKey]
}

export function attributeFlagsKey(projectKey: string, attributeId: number) {
  return ['attribute-flags', projectKey, attributeId]
}

export function attributeSegmentsKey(projectKey: string, attributeId: number) {
  return ['attribute-segments', projectKey, attributeId]
}

export function ruleChecksKey(projectKey: string, expressions: string[]) {
  return [...attributesKey(projectKey), 'check', expressions]
}

export function segmentsKey(projectKey: string) {
  return ['segments', projectKey]
}

export function segmentFlagsKey(projectKey: string, segmentId: number) {
  return ['segment-flags', projectKey, segmentId]
}

export function rolloutStrategiesKey(projectKey: string) {
  return ['rollout-strategies', projectKey]
}

export function invitationsKey(projectKey: string) {
  return ['invitations', projectKey]
}

export function membersKey(projectKey: string) {
  return ['members', projectKey]
}

export function rolesKey(projectKey: string) {
  return ['roles', projectKey]
}

export function invitationRolesKey(projectKey: string) {
  return ['roles', projectKey, 'invitation']
}

export function policiesKey(projectKey: string) {
  return ['policies', projectKey]
}

export function apiKeysKey(projectKey: string) {
  return ['api-keys', projectKey]
}

export const actionsKey = ['actions']

export const userApiKeysKey = ['user-api-keys']

export function oauthAuthorizationKey(query: OAuthAuthorizationQuery) {
  return ['oauth-authorization', query]
}

export const oauthGrantsKey = ['oauth-grants']

export const mcpServerKey = ['mcp-server']

export const auditLogsKey = ['audit-log']

export function projectAuditLogKey(projectKey: string) {
  return [...auditLogsKey, 'project', projectKey]
}

export function organizationAuditLogKey(organizationKey: string) {
  return [...auditLogsKey, 'organization', organizationKey]
}

export const totpKey = ['totp']

export const accountDeletionKey = ['account-deletion']

export const keysShowingUsers = [
  ['organization-members'],
  ['organization-invitations'],
  ['members'],
  ['invitations'],
  ['flag-versions'],
  ['change-requests'],
  ['api-keys'],
  ['audit-log']
]
