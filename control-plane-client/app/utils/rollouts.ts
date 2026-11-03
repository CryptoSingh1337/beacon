export const rolloutTypeItems = [
  { label: 'Percentage', value: 'PERCENTAGE', description: 'Serve the flag to a fixed share of subjects.' },
  { label: 'Gradual', value: 'GRADUAL', description: 'Raise the share step by step, counted from when a flag starts it.' }
] satisfies { label: string, value: RolloutType, description: string }[]

export function rolloutTypeLabel(type: RolloutType) {
  return rolloutTypeItems.find(item => item.value === type)?.label ?? type
}

export const rolloutUnitItems = [
  { label: 'minutes', value: 'minutes' },
  { label: 'hours', value: 'hours' },
  { label: 'days', value: 'days' }
] satisfies { label: string, value: RolloutUnit }[]

export interface RolloutStepState {
  uid: string
  amount?: number
  unit: RolloutUnit
  percentage?: number
}

export interface RolloutState {
  attribute?: string
  percentage?: number
  steps: RolloutStepState[]
  starts_at?: string
}

const defaultRolloutPercentage = 10

const defaultRolloutSteps: RolloutStep[] = [
  { after_minutes: 0, percentage: 10 },
  { after_minutes: rolloutUnitMinutes.days, percentage: 100 }
]

function rolloutOffset(minutes: number): { amount: number, unit: RolloutUnit } {
  if (minutes > 0 && minutes % rolloutUnitMinutes.days === 0) {
    return { amount: minutes / rolloutUnitMinutes.days, unit: 'days' }
  }
  if (minutes > 0 && minutes % rolloutUnitMinutes.hours === 0) {
    return { amount: minutes / rolloutUnitMinutes.hours, unit: 'hours' }
  }
  return { amount: minutes, unit: 'minutes' }
}

export function rolloutOffsetLabel(minutes: number) {
  const { amount, unit } = rolloutOffset(minutes)
  return `${amount} ${amount === 1 ? unit.slice(0, -1) : unit}`
}

function rolloutStepState(step: RolloutStep, uid: string): RolloutStepState {
  return { uid, ...rolloutOffset(step.after_minutes), percentage: step.percentage }
}

export function rolloutState(rollout?: { config: RolloutConfig, starts_at?: string } | null): RolloutState {
  return {
    attribute: rollout?.config.attribute,
    percentage: rollout?.config.percentage ?? defaultRolloutPercentage,
    steps: (rollout?.config.steps ?? defaultRolloutSteps).map((step, index) => rolloutStepState(step, String(index))),
    starts_at: rollout?.starts_at
  }
}

export function canAddRolloutStep(steps: RolloutStepState[]) {
  return steps.length < maxRolloutSteps && (steps.at(-1)?.percentage ?? 0) < 100
}

export function addRolloutStep(steps: RolloutStepState[]) {
  const last = steps.at(-1)
  const afterMinutes = (last ? rolloutStepMinutes(last) : 0) + rolloutUnitMinutes.days
  steps.push(rolloutStepState({ after_minutes: afterMinutes, percentage: 100 }, crypto.randomUUID()))
}

function percentageRollout(rollout: { attribute: string, percentage: number }) {
  return { type: 'PERCENTAGE' as const, config: { schema: 'v1' as const, attribute: rollout.attribute, percentage: rollout.percentage } }
}

function gradualRollout(rollout: { attribute: string, steps: RolloutStepFormInput[] }) {
  return {
    type: 'GRADUAL' as const,
    config: {
      schema: 'v1' as const,
      attribute: rollout.attribute,
      steps: rollout.steps.map(step => ({ after_minutes: rolloutStepMinutes(step), percentage: step.percentage }))
    }
  }
}

export function rolloutStrategyInput(form: RolloutStrategyFormInput): RolloutStrategyInput {
  const fields = { name: form.name, description: form.description }
  return form.type === 'PERCENTAGE'
    ? { ...fields, ...percentageRollout(form) }
    : { ...fields, ...gradualRollout(form) }
}

export function flagRolloutInput(rollout: FlagRolloutFormInput): FlagRolloutInput | null {
  switch (rollout.serve) {
    case 'everyone':
      return null
    case 'PERCENTAGE':
      return percentageRollout(rollout)
    case 'GRADUAL':
      return { ...gradualRollout(rollout), starts_at: rollout.starts_at ?? new Date().toISOString() }
  }
}

export function rolloutProgress(start: number, steps: RolloutStep[]) {
  const now = Date.now()
  const marks = steps.map(step => ({ at: start + step.after_minutes * 60_000, percentage: step.percentage }))
  return {
    current: marks.filter(mark => mark.at <= now).at(-1),
    next: marks.find(mark => mark.at > now)
  }
}

export function flagRolloutLabel(rollout: FlagRollout) {
  if (rollout.type === 'PERCENTAGE') {
    return `${rollout.config.percentage ?? 0}%`
  }
  const start = rollout.starts_at ? Date.parse(rollout.starts_at) : Date.now()
  const { current } = rolloutProgress(start, rollout.config.steps ?? [])
  return `${current?.percentage ?? 0}% · ramp`
}

export function rolloutSummary({ type, config }: Pick<RolloutStrategy, 'type' | 'config'>) {
  if (type === 'PERCENTAGE') {
    return `${config.percentage ?? 0}%`
  }
  const steps = config.steps ?? []
  const first = steps[0]
  const last = steps.at(-1)
  if (!first || !last) {
    return '—'
  }
  if (steps.length === 1) {
    return last.after_minutes ? `${last.percentage}% after ${rolloutOffsetLabel(last.after_minutes)}` : `${last.percentage}%`
  }
  return `${first.percentage}% → ${last.percentage}% · ${steps.length} steps over ${rolloutOffsetLabel(last.after_minutes)}`
}
