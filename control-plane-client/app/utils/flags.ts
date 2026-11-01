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
  rules: FlagRuleState[]
  fallback: { serve: 'default' | 'value', id?: string, value: string }
  starts_at?: string
  ends_at?: string
}

export function newFlagRule(type: FlagType): FlagRuleState {
  return { uid: crypto.randomUUID(), expression: '', value: defaultFlagValues[type] }
}

export function flagFormState(flag?: Flag): FlagFormState {
  if (!flag) {
    return { type: 'BOOLEAN', rules: [], fallback: { serve: 'value', value: defaultFlagValues.BOOLEAN } }
  }
  const last = flag.rules.at(-1)
  const catchAll = last?.expression === null ? last : undefined
  return {
    key: flag.key,
    type: flag.type,
    name: flag.name,
    description: flag.description ?? undefined,
    rules: flag.rules
      .filter(rule => rule !== catchAll)
      .map(rule => ({ uid: rule.id, id: rule.id, expression: rule.expression ?? '', value: flagValueText(flag.type, rule.value) })),
    fallback: catchAll
      ? { serve: 'value', id: catchAll.id, value: flagValueText(flag.type, catchAll.value) }
      : { serve: 'default', value: defaultFlagValues[flag.type] },
    starts_at: flag.starts_at,
    ends_at: flag.ends_at ?? undefined
  }
}

export function flagInput({ fallback, ...flag }: FlagFormInput): FlagInput {
  return {
    ...flag,
    rules: fallback.serve === 'value'
      ? [...flag.rules, { id: fallback.id, expression: null, value: fallback.value }]
      : flag.rules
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
  NO_MATCH: 'No rule matched.'
}

export function flagRuleLabel(flag: Flag, ruleId: string) {
  const index = flag.rules.findIndex(rule => rule.id === ruleId)
  return flag.rules[index]?.expression === null ? 'Everyone else' : `Rule ${index + 1}`
}
