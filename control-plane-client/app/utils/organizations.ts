const organizationRoleActions: Record<OrganizationRole, OrganizationAction[]> = {
  OWNER: ['organization:read', 'organization:update', 'organization:delete', 'organization_member:manage', 'organization_audit_log:read', 'project:create'],
  ADMIN: ['organization:read', 'organization:update', 'organization_member:manage', 'organization_audit_log:read', 'project:create'],
  MEMBER: ['organization:read']
}

const organizationRoleLabels: Record<OrganizationRole, string> = {
  OWNER: 'Owner',
  ADMIN: 'Admin',
  MEMBER: 'Member'
}

const organizationRoleDescriptions: Record<OrganizationRole, string> = {
  OWNER: 'Everything, including deleting the organization and managing owners.',
  ADMIN: 'Manages members and creates projects. Owns every project.',
  MEMBER: 'Sees only the projects they\'re added to.'
}

export function organizationCan(organization: OrganizationWithRole, action: OrganizationAction) {
  return organizationRoleActions[organization.role].includes(action)
}

export function organizationRoleLabel(role: OrganizationRole) {
  return organizationRoleLabels[role]
}

export function organizationRoleItems(organization: OrganizationWithRole) {
  return organizationRoles
    .filter(role => role !== 'OWNER' || organization.role === 'OWNER')
    .map(role => ({ value: role, label: organizationRoleLabels[role], description: organizationRoleDescriptions[role] }))
}

export function lastOrganization(organizations: OrganizationWithRole[] | undefined, lastKey: string | null) {
  return organizations?.find(candidate => candidate.key === lastKey) ?? organizations?.[0]
}
