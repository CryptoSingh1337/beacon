const actionGroupLabels: Record<string, string> = {
  project: 'Project',
  environment: 'Environments',
  flag: 'Flags',
  change_request: 'Change requests',
  member: 'Members',
  attribute: 'Attributes',
  rollout_strategy: 'Rollout strategies',
  project_audit_log: 'Audit log',
  segment: 'Segments'
}

export function groupActions<T extends { name: string }>(actions: T[]) {
  const groups = new Map<string, T[]>()
  for (const action of actions) {
    const resource = action.name.split(':')[0]!
    groups.set(resource, [...(groups.get(resource) ?? []), action])
  }
  return [...groups].map(([resource, actions]) => ({
    resource,
    label: actionGroupLabels[resource] ?? resource,
    actions
  }))
}
