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

export function toLocalDateTime(value?: string) {
  if (!value) {
    return ''
  }
  const date = new Date(value)
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
}
