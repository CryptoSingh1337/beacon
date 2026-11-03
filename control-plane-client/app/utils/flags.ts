export const flagTypeItems = [
  { label: 'Boolean', value: 'BOOLEAN' },
  { label: 'String', value: 'STRING' },
  { label: 'Number', value: 'NUMBER' },
  { label: 'JSON', value: 'JSON' }
] satisfies { label: string, value: FlagType }[]

export function flagTypeLabel(type: FlagType) {
  return flagTypeItems.find(item => item.value === type)?.label ?? type
}

export const defaultFlagValues: Record<FlagType, string> = {
  BOOLEAN: 'true',
  STRING: '',
  NUMBER: '',
  JSON: '{}'
}

export function flagValueText(type: FlagType, value: FlagValue) {
  return type === 'JSON' ? JSON.stringify(value, null, 2) : String(value)
}

export function flagKeyFromName(name: string) {
  return name.trim().toLowerCase().replace(/\s+/g, '_').replace(/[^a-z0-9_-]/g, '').slice(0, 64)
}

export function flagTagFromText(text: string) {
  return text.trim().toLowerCase().replace(/\s+/g, '-').replace(/[^a-z0-9_-]/g, '').slice(0, 64)
}

export const flagLifetimeItems = [
  { label: 'Temporary', value: true, description: 'Remove it once the rollout is done.' },
  { label: 'Permanent', value: false, description: 'It stays, such as a kill switch or a setting.' }
]

export function flagLifetimeLabel(flag: Pick<Flag, 'temporary'>) {
  return flag.temporary ? 'Temporary' : 'Permanent'
}

export interface FlagRuleState {
  uid: string
  id?: string
  expression: string
  value: string
}

export interface FlagFormState {
  key?: string
  type: FlagType
  name?: string
  description?: string
  tags: string[]
  temporary: boolean
  rules: FlagRuleState[]
  fallback: { serve: 'default' | 'value', id?: string, value: string }
  rollout: RolloutState & { serve: 'everyone' | RolloutType }
  starts_at?: string
  ends_at?: string
}

export function newFlagRule(type: FlagType): FlagRuleState {
  return { uid: crypto.randomUUID(), expression: '', value: defaultFlagValues[type] }
}

export function flagFormState(flag?: Flag): FlagFormState {
  if (!flag) {
    return { type: 'BOOLEAN', tags: [], temporary: true, rules: [], fallback: { serve: 'value', value: defaultFlagValues.BOOLEAN }, rollout: { serve: 'everyone', ...rolloutState() } }
  }
  const last = flag.rules.at(-1)
  const catchAll = last?.expression === null ? last : undefined
  return {
    key: flag.key,
    type: flag.type,
    name: flag.name,
    description: flag.description ?? undefined,
    tags: flag.tags,
    temporary: flag.temporary,
    rules: flag.rules
      .filter(rule => rule !== catchAll)
      .map(rule => ({ uid: rule.id, id: rule.id, expression: rule.expression ?? '', value: flagValueText(flag.type, rule.value) })),
    fallback: catchAll
      ? { serve: 'value', id: catchAll.id, value: flagValueText(flag.type, catchAll.value) }
      : { serve: 'default', value: defaultFlagValues[flag.type] },
    rollout: { serve: flag.rollout?.type ?? 'everyone', ...rolloutState(flag.rollout) },
    starts_at: flag.starts_at,
    ends_at: flag.ends_at ?? undefined
  }
}

export function flagInput({ fallback, rollout, ...flag }: FlagFormInput): FlagInput {
  return {
    ...flag,
    rules: fallback.serve === 'value'
      ? [...flag.rules, { id: fallback.id, expression: null, value: fallback.value }]
      : flag.rules,
    rollout: flagRolloutInput(rollout)
  }
}

export function flagSchedule(flag: Flag) {
  if (Date.parse(flag.starts_at) > Date.now()) {
    return { label: 'Starts', date: flag.starts_at }
  }
  if (flag.ends_at) {
    return { label: isExpired(flag.ends_at) ? 'Ended' : 'Ends', date: flag.ends_at }
  }
  return undefined
}

export const flagDefaultReasons: Record<Exclude<FlagTestReason, 'MATCHED'>, string> = {
  DISABLED: 'The flag is off.',
  NOT_STARTED: 'The schedule hasn\'t started.',
  ENDED: 'The schedule has ended.',
  NOT_IN_ROLLOUT: 'The subject is outside the rollout.',
  NO_MATCH: 'No rule matched.'
}

const everyoneElseLabel = 'Everyone else'

export function flagRuleLabel(rule: FlagRule, index: number) {
  return rule.expression === null ? everyoneElseLabel : `Rule ${index + 1}`
}

export type FlagSnapshot = Pick<FlagVersion, 'name' | 'description' | 'rules' | 'rollout' | 'starts_at' | 'ends_at'>

export type FlagChangeStatus = 'unchanged' | 'changed' | 'added' | 'removed' | 'moved'

interface FlagFieldComparison {
  kind: 'text' | 'time'
  key: string
  label: string
  status: FlagChangeStatus
  before: string | null
  after: string | null
}

interface FlagRuleComparison {
  kind: 'rule'
  key: string
  label: string
  status: FlagChangeStatus
  before: FlagRule | null
  after: FlagRule | null
  from?: number
  to?: number
}

interface FlagRolloutComparison {
  kind: 'rollout'
  key: string
  label: string
  status: FlagChangeStatus
  before: FlagRollout | null
  after: FlagRollout | null
}

export type FlagComparison = FlagFieldComparison | FlagRuleComparison | FlagRolloutComparison

function sameInstant(before: string | null, after: string | null) {
  return before === after || (before !== null && after !== null && Date.parse(before) === Date.parse(after))
}

function sameRule(before: FlagRule, after: FlagRule) {
  return before.expression === after.expression && JSON.stringify(before.value) === JSON.stringify(after.value)
}

function longestIncreasing(positions: number[]) {
  const lengths = positions.map(() => 1)
  const previous = positions.map(() => -1)
  positions.forEach((position, index) => {
    for (let earlier = 0; earlier < index; earlier++) {
      if (positions[earlier]! < position && lengths[earlier]! + 1 > lengths[index]!) {
        lengths[index] = lengths[earlier]! + 1
        previous[index] = earlier
      }
    }
  })
  const kept = new Set<number>()
  for (let index = lengths.indexOf(Math.max(0, ...lengths)); index >= 0; index = previous[index]!) {
    kept.add(index)
  }
  return kept
}

function sameRollout(before: FlagRollout, after: FlagRollout) {
  return before.type === after.type
    && JSON.stringify(before.config) === JSON.stringify(after.config)
    && sameInstant(before.starts_at ?? null, after.starts_at ?? null)
}

function presenceStatus<T>(before: T | null, after: T | null, same: (before: T, after: T) => boolean): FlagChangeStatus {
  if (!before && !after) {
    return 'unchanged'
  }
  if (!before) {
    return 'added'
  }
  if (!after) {
    return 'removed'
  }
  return same(before, after) ? 'unchanged' : 'changed'
}

function ruleStatus(before: FlagRule | null, after: FlagRule, moved: boolean): FlagChangeStatus {
  if (!before) {
    return 'added'
  }
  if (!sameRule(before, after)) {
    return 'changed'
  }
  return moved ? 'moved' : 'unchanged'
}

function compareRules(before: FlagRule[], after: FlagRule[]): FlagRuleComparison[] {
  const targetedBefore = before.filter(rule => rule.expression !== null)
  const targetedAfter = after.filter(rule => rule.expression !== null)
  const positionBefore = new Map(targetedBefore.map((rule, index) => [rule.id, index]))
  const kept = targetedAfter.filter(rule => positionBefore.has(rule.id))
  const inOrder = longestIncreasing(kept.map(rule => positionBefore.get(rule.id)!))
  const moved = new Set(kept.filter((_, index) => !inOrder.has(index)).map(rule => rule.id))

  const comparisons: FlagRuleComparison[] = targetedAfter.map((rule, index) => {
    const position = positionBefore.get(rule.id)
    const previous = position === undefined ? null : targetedBefore[position]!
    const move = position !== undefined && moved.has(rule.id) ? { from: position + 1, to: index + 1 } : {}
    return { kind: 'rule', key: rule.id, label: flagRuleLabel(rule, index), status: ruleStatus(previous, rule, moved.has(rule.id)), before: previous, after: rule, ...move }
  })

  const remaining = new Set(targetedAfter.map(rule => rule.id))
  targetedBefore.forEach((rule, index) => {
    if (!remaining.has(rule.id)) {
      comparisons.push({ kind: 'rule', key: rule.id, label: flagRuleLabel(rule, index), status: 'removed', before: rule, after: null })
    }
  })

  const catchAllBefore = before.find(rule => rule.expression === null) ?? null
  const catchAllAfter = after.find(rule => rule.expression === null) ?? null
  comparisons.push({
    kind: 'rule',
    key: 'everyone-else',
    label: everyoneElseLabel,
    status: presenceStatus(catchAllBefore, catchAllAfter, sameRule),
    before: catchAllBefore,
    after: catchAllAfter
  })
  return comparisons
}

export function compareFlagSnapshots(before: FlagSnapshot, after: FlagSnapshot): FlagComparison[] {
  const status = (same: boolean): FlagChangeStatus => same ? 'unchanged' : 'changed'
  return [
    { kind: 'text', key: 'name', label: 'Name', status: status(before.name === after.name), before: before.name, after: after.name },
    { kind: 'text', key: 'description', label: 'Description', status: status(before.description === after.description), before: before.description, after: after.description },
    { kind: 'time', key: 'starts_at', label: 'Starts', status: status(sameInstant(before.starts_at, after.starts_at)), before: before.starts_at, after: after.starts_at },
    { kind: 'time', key: 'ends_at', label: 'Ends', status: status(sameInstant(before.ends_at, after.ends_at)), before: before.ends_at, after: after.ends_at },
    { kind: 'rollout', key: 'rollout', label: 'Rollout', status: presenceStatus(before.rollout, after.rollout, sameRollout), before: before.rollout, after: after.rollout },
    ...compareRules(before.rules, after.rules)
  ]
}

export function sameFlagSnapshots(before: FlagSnapshot, after: FlagSnapshot) {
  return compareFlagSnapshots(before, after).every(comparison => comparison.status === 'unchanged')
}

function changeLabel(comparison: FlagComparison) {
  if (comparison.kind === 'time') {
    return 'Schedule'
  }
  const named = comparison.kind === 'rule' && comparison.key !== 'everyone-else' && comparison.status !== 'changed'
  return named ? `${comparison.label} ${comparison.status}` : comparison.label
}

export function flagChangeSummary(comparisons: FlagComparison[]) {
  const labels = comparisons.filter(comparison => comparison.status !== 'unchanged').map(changeLabel)
  return [...new Set(labels)].join(', ')
}

type PromotedFlag = FlagSnapshot & Pick<Flag, 'tags' | 'temporary'>

function promotedRollout(source: FlagRollout | null, target: FlagRollout | null): FlagRollout | null {
  if (source?.type !== 'GRADUAL') {
    return source
  }
  const sameRamp = target?.type === source.type && JSON.stringify(target.config) === JSON.stringify(source.config)
  return { ...source, starts_at: sameRamp ? target.starts_at : new Date().toISOString() }
}

export function promotedFlag({ source, target }: FlagPair): PromotedFlag {
  return {
    name: source.name,
    description: source.description,
    rules: source.rules,
    rollout: promotedRollout(source.rollout, target?.rollout ?? null),
    starts_at: source.starts_at,
    ends_at: source.ends_at,
    tags: source.tags,
    temporary: source.temporary
  }
}

function textComparison(key: string, label: string, before: string | null, after: string | null): FlagComparison {
  return { kind: 'text', key, label, status: before === after ? 'unchanged' : 'changed', before, after }
}

export function comparePromotion(pair: FlagPair): FlagComparison[] {
  const after = promotedFlag(pair)
  const before = pair.target ?? after
  return [
    ...compareFlagSnapshots(before, after),
    textComparison('tags', 'Tags', before.tags.join(', ') || null, after.tags.join(', ') || null),
    textComparison('lifetime', 'Lifetime', flagLifetimeLabel(before), flagLifetimeLabel(after))
  ]
}

export function promotionBlocker({ source, target }: FlagPair, to: Environment) {
  if (target?.archived_at) {
    return `Archived in ${to.name}`
  }
  if (target && target.type !== source.type) {
    return `Another type in ${to.name}`
  }
  return null
}

const promotionChangeGroups: Record<string, string> = {
  name: 'name',
  description: 'description',
  starts_at: 'schedule',
  ends_at: 'schedule',
  rollout: 'rollout',
  tags: 'tags',
  lifetime: 'lifetime'
}

export function promotionSummary(pair: FlagPair) {
  if (!pair.target) {
    return 'Creates the flag'
  }
  const changed = comparePromotion(pair).filter(comparison => comparison.status !== 'unchanged')
  const groups = [...new Set(changed.map(comparison => comparison.kind === 'rule' ? 'rules' : promotionChangeGroups[comparison.key]))].join(', ')
  return groups ? groups[0]!.toUpperCase() + groups.slice(1) : 'Same'
}

export function flagSummary(flag: Flag) {
  const count = flag.rules.length
  const rules = count ? `${count} ${count === 1 ? 'rule' : 'rules'}` : 'No rules'
  return flag.rollout ? `${rules} · ${flagRolloutLabel(flag.rollout)}` : rules
}
