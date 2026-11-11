export interface ChangeRequestTitleParts {
  before: string
  target: string
  after: string
  mono: boolean
}

export const changeRequestStatusItems = [
  { label: 'Pending', value: 'PENDING' },
  { label: 'Applied', value: 'APPLIED' },
  { label: 'Closed', value: 'CLOSED' }
] satisfies { label: string, value: ChangeRequestStatus }[]

export function targetsSeveralFlags(request: ChangeRequest) {
  return (request.change.flags?.length ?? 0) > 1
}

function titleVerb(request: ChangeRequest) {
  const { change } = request
  switch (request.type) {
    case 'FLAG_CREATE':
      return 'Create '
    case 'FLAG_UPDATE':
      return 'Edit '
    case 'FLAG_DELETE':
      return 'Delete '
    case 'FLAG_PATCH':
      if (change.enabled !== undefined) {
        return change.enabled ? 'Turn on ' : 'Turn off '
      }
      return 'Edit the tags of '
    case 'FLAG_RESTORE':
      return `Restore version ${change.restore_version} of `
    case 'FLAG_ARCHIVE':
      return 'Archive '
    case 'FLAG_UNARCHIVE':
      return 'Unarchive '
    case 'FLAG_PROMOTE':
      return 'Promote '
    case 'SEGMENT_UPDATE':
      return 'Edit the segment '
  }
}

export function changeRequestTitle(request: ChangeRequest, environments: Environment[]): ChangeRequestTitleParts {
  const source = environments.find(environment => environment.id === request.change.source_environment_id)
  return {
    before: titleVerb(request),
    target: request.target_name,
    after: request.type === 'FLAG_PROMOTE' ? ` from ${source?.name ?? 'another environment'}` : '',
    mono: !targetsSeveralFlags(request)
  }
}

export function changeRequestStatusLabel(status: ChangeRequestStatus) {
  return changeRequestStatusItems.find(item => item.value === status)?.label ?? status
}

export function changeRequestTouchesFlag(request: ChangeRequest, flag: Flag) {
  switch (request.type) {
    case 'FLAG_CREATE':
      return request.change.key === flag.key
    case 'FLAG_ARCHIVE':
    case 'FLAG_UNARCHIVE':
    case 'FLAG_PROMOTE':
      return !!request.change.flags?.some(item => item.key === flag.key)
  }
  return request.target_name === flag.key
}

export function proposedSnapshot(change: ChangeRequestChange): FlagSnapshot {
  return {
    name: change.name ?? '',
    description: change.description ?? null,
    rules: (change.rules ?? []).map((rule, index) => rule.id ? rule : { ...rule, id: `new-${index}` }),
    rollout: change.rollout ?? null,
    starts_at: change.starts_at ?? '',
    ends_at: change.ends_at ?? null
  }
}

function tagsText(tags: string[] | undefined) {
  return tags?.join(', ') || null
}

export function comparePatch(change: ChangeRequestChange): FlagComparison[] {
  const before = change.before ?? {}
  const comparisons: FlagComparison[] = []
  if (change.enabled !== undefined) {
    comparisons.push(textComparison('enabled', 'Enabled', before.enabled ? 'On' : 'Off', change.enabled ? 'On' : 'Off'))
  }
  if (change.tags !== undefined) {
    comparisons.push(textComparison('tags', 'Tags', tagsText(before.tags), tagsText(change.tags)))
  }
  if (change.temporary !== undefined) {
    comparisons.push(textComparison('lifetime', 'Lifetime', flagLifetimeLabel({ temporary: !!before.temporary }), flagLifetimeLabel({ temporary: change.temporary })))
  }
  return comparisons
}

export function describeCreate(change: ChangeRequestChange): FlagComparison[] {
  const snapshot = proposedSnapshot(change)
  return [
    textComparison('key', 'Key', change.key ?? null, change.key ?? null),
    textComparison('type', 'Type', change.type ? flagTypeLabel(change.type) : null, change.type ? flagTypeLabel(change.type) : null),
    textComparison('tags', 'Tags', tagsText(change.tags), tagsText(change.tags)),
    textComparison('lifetime', 'Lifetime', flagLifetimeLabel({ temporary: !!change.temporary }), flagLifetimeLabel({ temporary: !!change.temporary })),
    ...compareFlagSnapshots(snapshot, snapshot).filter(comparison => comparison.kind !== 'time' || comparison.after)
  ]
}

export function compareSegment(segment: Segment | null, change: ChangeRequestChange): FlagComparison[] {
  return [
    textComparison('name', 'Name', segment?.name ?? null, change.name ?? null),
    textComparison('description', 'Description', segment?.description ?? null, change.description ?? null),
    textComparison('expression', 'Rule', segment?.expression ?? null, change.expression ?? null, 'expression')
  ]
}
