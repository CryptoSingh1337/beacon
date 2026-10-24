const permissionGroupLabels: Record<string, string> = {
  project: 'Project',
  environment: 'Environments',
  member: 'Members',
  api_key: 'API keys'
}

export function groupPermissions(permissions: PermissionInfo[]) {
  const groups = new Map<string, PermissionInfo[]>()
  for (const permission of permissions) {
    const resource = permission.name.split(':')[0]!
    groups.set(resource, [...(groups.get(resource) ?? []), permission])
  }
  return [...groups].map(([resource, permissions]) => ({
    resource,
    label: permissionGroupLabels[resource] ?? resource,
    permissions
  }))
}
