import { z } from 'zod'
import { email, requiredString } from './validation'

const name = requiredString('Name')
  .refine(value => [...value].length <= 255, 'Name must be at most 255 characters')

const description = z.string()
  .trim()
  .refine(value => [...value].length <= 500, 'Description must be at most 500 characters')
  .optional()
  .transform(value => value || undefined)

const id = z.number().int().positive()

export const keyPattern = /^[\w-]{22}$/

const actionPattern = /^(\*|[a-z_*]+:[a-z_*]+)$/

const resourcePattern = /^(\*|project\/[\w*-]+(\/environment\/[a-z0-9_*-]+)?)$/

export const projectSchema = z.object({
  name,
  description
})

export const environmentSchema = z.object({
  name,
  description
})

export const environmentUpdateSchema = environmentSchema.extend({
  version: id
})

export const environmentProtectionSchema = z.object({
  environment_id: id,
  protected: z.boolean()
})

const builtInRoleLabels: Record<string, string> = {
  OWNER: 'Owner',
  EDITOR: 'Editor',
  VIEWER: 'Viewer'
}

export function roleLabel(name: string) {
  return builtInRoleLabels[name] ?? name
}

export const invitationSchema = z.object({
  email,
  role_id: z.number({ error: 'Choose a role' }).int().positive()
})

export const acceptInvitationSchema = z.object({
  token: requiredString('Token')
})

export const maxMemberRoles = 10

export const memberRolesSchema = z.object({
  role_ids: z.array(id)
    .min(1, 'Choose at least one role')
    .max(maxMemberRoles, `Choose at most ${maxMemberRoles} roles`)
})

export const memberRolesUpdateSchema = memberRolesSchema.extend({
  version: id
})

export const maxPolicyStatements = 20

export const maxStatementEntries = 20

const statementSchema = z.object({
  effect: z.enum(['ALLOW', 'DENY']),
  actions: z.array(z.string())
    .min(1, 'Choose at least one action')
    .max(maxStatementEntries, `Choose at most ${maxStatementEntries} actions`)
    .refine(actions => actions.every(action => action.length <= 128 && actionPattern.test(action)), 'Use action names such as flag:create, or patterns such as flag:*'),
  resources: z.array(z.string())
    .min(1, 'Choose at least one resource')
    .max(maxStatementEntries, `Choose at most ${maxStatementEntries} resources`)
    .refine(resources => resources.every(resource => resource.length <= 160 && resourcePattern.test(resource)), 'Use resources such as project/* or project/*/environment/production')
})

const policyDocumentSchema = z.object({
  schema: z.literal('v1'),
  statements: z.array(statementSchema)
    .min(1, 'Add at least one statement')
    .max(maxPolicyStatements, `Add at most ${maxPolicyStatements} statements`)
})

export const memberPolicySchema = z.object({
  document: policyDocumentSchema
})

export const memberPolicyUpdateSchema = memberPolicySchema.extend({
  version: id
})

export const memberPolicyRemoveSchema = z.object({
  version: id
})

export const maxRolePolicies = 10

export const roleSchema = z.object({
  name,
  description,
  policy_ids: z.array(id).max(maxRolePolicies, `Choose at most ${maxRolePolicies} policies`)
})

export const roleUpdateSchema = roleSchema.extend({
  version: id
})

export const policySchema = z.object({
  name,
  description,
  document: policyDocumentSchema
})

export const policyUpdateSchema = policySchema.extend({
  version: id
})

export const apiKeySchema = z.object({
  name,
  action_ids: z.array(id).min(1, 'Choose at least one action'),
  expires_at: z.iso.datetime().optional()
})

const flagKeyPattern = /^[a-z0-9_-]+$/

const flagKey = requiredString('Key')
  .max(64, 'Key must be at most 64 characters')
  .regex(flagKeyPattern, 'Use only a-z, 0-9, _ and -')

const instant = z.iso.datetime({ offset: true })

export const maxFlagRules = 50

export const maxFlagTags = 20

export const maxArchivedFlags = 100

export const maxPromotedFlags = 100

const flagRuleSchema = z.object({
  id: z.string().optional(),
  expression: z.string().nullable(),
  value: z.json()
})

const flagTags = z.array(z.string()
  .min(1, 'A tag can\'t be empty')
  .max(64, 'A tag is at most 64 characters')
  .regex(flagKeyPattern, 'Tags use only a-z, 0-9, _ and -'))
  .max(maxFlagTags, `Add at most ${maxFlagTags} tags`)
  .refine(tags => new Set(tags).size === tags.length, 'Each tag can be added once')

export const maxRolloutSteps = 20

const maxRolloutStepMinutes = 365 * 24 * 60

export const rolloutUnitMinutes = { minutes: 1, hours: 60, days: 24 * 60 }

export function rolloutStepMinutes(step: { amount?: number, unit: RolloutUnit }) {
  return (step.amount ?? 0) * rolloutUnitMinutes[step.unit]
}

const rolloutPercentage = z.number({ error: 'Enter a percentage' })
  .min(0, 'Use 0 to 100')
  .max(100, 'Use 0 to 100')
  .refine(value => Math.abs(value * 100 - Math.round(value * 100)) < 1e-9, 'Use at most two decimals')

const rolloutAttribute = z.string({ error: 'Choose an identifier attribute' })
  .min(1, 'Choose an identifier attribute')

function risingSteps<T extends { percentage: number }>(minutes: (step: T) => number, timeField: string) {
  return (steps: T[], context: z.RefinementCtx) => {
    steps.forEach((step, index) => {
      if (minutes(step) > maxRolloutStepMinutes) {
        context.addIssue({ code: 'custom', message: 'At most a year', path: [index, timeField] })
      }
      const before = steps[index - 1]
      if (!before) {
        return
      }
      if (minutes(step) <= minutes(before)) {
        context.addIssue({ code: 'custom', message: 'Must be later', path: [index, timeField] })
      }
      if (step.percentage <= before.percentage) {
        context.addIssue({ code: 'custom', message: 'Must be higher', path: [index, 'percentage'] })
      }
    })
  }
}

const rolloutStepSchema = z.object({
  after_minutes: z.number().int().min(0),
  percentage: rolloutPercentage
})

const rolloutStepFormSchema = z.object({
  uid: z.string(),
  amount: z.number({ error: 'Enter a number' }).int('Use a whole number').min(0, 'Use 0 or more'),
  unit: z.enum(['minutes', 'hours', 'days']),
  percentage: rolloutPercentage
})

function rolloutStepList<T extends z.ZodType<{ percentage: number }>>(step: T) {
  return z.array(step)
    .min(1, 'Add at least one step')
    .max(maxRolloutSteps, `Add at most ${maxRolloutSteps} steps`)
}

const rolloutSteps = rolloutStepList(rolloutStepSchema)
  .superRefine(risingSteps(step => step.after_minutes, 'after_minutes'))

const rolloutStepsForm = rolloutStepList(rolloutStepFormSchema)
  .superRefine(risingSteps<RolloutStepFormInput>(rolloutStepMinutes, 'amount'))

const percentageRolloutSchema = z.object({
  type: z.literal('PERCENTAGE'),
  config: z.object({ schema: z.literal('v1'), attribute: rolloutAttribute, percentage: rolloutPercentage })
})

const gradualRolloutSchema = z.object({
  type: z.literal('GRADUAL'),
  config: z.object({ schema: z.literal('v1'), attribute: rolloutAttribute, steps: rolloutSteps })
})

const rolloutStrategyFields = { name, description }

export const rolloutStrategySchema = z.discriminatedUnion('type', [
  percentageRolloutSchema.extend(rolloutStrategyFields),
  gradualRolloutSchema.extend(rolloutStrategyFields)
])

export const rolloutStrategyUpdateSchema = rolloutStrategySchema.and(z.object({ version: id }))

const flagRolloutSchema = z.discriminatedUnion('type', [
  percentageRolloutSchema,
  gradualRolloutSchema.extend({ starts_at: instant })
])

const rolloutPercentageFields = { attribute: rolloutAttribute, percentage: rolloutPercentage }

const rolloutGradualFields = { attribute: rolloutAttribute, steps: rolloutStepsForm }

export const rolloutStrategyFormSchema = z.discriminatedUnion('type', [
  z.object({ ...rolloutStrategyFields, type: z.literal('PERCENTAGE'), ...rolloutPercentageFields }),
  z.object({ ...rolloutStrategyFields, type: z.literal('GRADUAL'), ...rolloutGradualFields })
])

const flagRolloutFormSchema = z.discriminatedUnion('serve', [
  z.object({ serve: z.literal('everyone') }),
  z.object({ serve: z.literal('PERCENTAGE'), ...rolloutPercentageFields }),
  z.object({ serve: z.literal('GRADUAL'), ...rolloutGradualFields, starts_at: instant.optional() })
])

export const flagSchema = z.object({
  key: flagKey,
  type: z.enum(['BOOLEAN', 'STRING', 'NUMBER', 'JSON']),
  name,
  description,
  tags: flagTags.optional(),
  temporary: z.boolean().optional(),
  rules: z.array(flagRuleSchema).max(maxFlagRules, `Add at most ${maxFlagRules} rules`),
  rollout: flagRolloutSchema.nullable().optional(),
  starts_at: instant.optional(),
  ends_at: instant.optional()
})

export const flagUpdateSchema = flagSchema
  .omit({ key: true, type: true, tags: true, temporary: true })
  .extend({ rollout: flagRolloutSchema.nullable(), starts_at: instant, version: id })

export const flagPatchSchema = z.object({
  enabled: z.boolean().optional(),
  tags: flagTags.optional(),
  temporary: z.boolean().optional()
}).refine(patch => Object.values(patch).some(value => value !== undefined), 'Change enabled, tags or temporary')

export const flagTagsSchema = z.object({
  tags: flagTags,
  temporary: z.boolean()
})

export const flagIdsSchema = z.object({
  flag_ids: z.array(id).min(1, 'Choose at least one flag').max(maxArchivedFlags, `Choose at most ${maxArchivedFlags} flags`)
})

export const flagRestoreSchema = z.object({ version: id })

export const flagPromoteSchema = z.object({
  source_environment_id: id,
  flags: z.array(z.object({
    key: z.string().regex(flagKeyPattern),
    version: id,
    target_version: id.nullable()
  })).min(1, 'Choose at least one flag').max(maxPromotedFlags, `Choose at most ${maxPromotedFlags} flags`)
})

function isJsonObject(text: string) {
  try {
    const value = JSON.parse(text)
    return typeof value === 'object' && value !== null
  } catch {
    return false
  }
}

function isJsonRecord(text: string) {
  try {
    const value = JSON.parse(text)
    return typeof value === 'object' && value !== null && !Array.isArray(value)
  } catch {
    return false
  }
}

const jsonRecord = z.record(z.string(), z.json())

const jsonRecordText = z.string()
  .refine(isJsonRecord, 'Enter a JSON object')
  .transform(value => JSON.parse(value))

export const flagTestSchema = z.object({ data: jsonRecord })

export const ruleKeywords = new Set(['and', 'or', 'not', 'in', 'one', 'all', 'of', 'segment', 'true', 'false'])

const attributePathPattern = /^[a-zA-Z][a-zA-Z0-9]*(\.[a-zA-Z][a-zA-Z0-9]*)*$/

export const maxAllowedValues = 250

const attributePath = requiredString('Path')
  .max(255, 'Path must be at most 255 characters')
  .regex(attributePathPattern, 'Use dot-separated letters and digits, each part starting with a letter, such as Rider.city')
  .refine(path => !path.split('.').some(segment => ruleKeywords.has(segment)), 'No part can be a reserved word in rules, such as in or true')

const allowedValues = z.array(z.string())
  .max(maxAllowedValues, `Add at most ${maxAllowedValues} values`)
  .refine(values => values.every(value => value !== '' && [...value].length <= 255), 'Each value must be 1 to 255 characters')
  .refine(values => new Set(values).size === values.length, 'Each value can appear only once')

export const attributeSchema = z.object({
  path: attributePath,
  type: z.enum(['NUMBER', 'STRING', 'BOOLEAN', 'NUMBER_LIST', 'STRING_LIST']),
  description,
  allowed_values: allowedValues,
  identifier: z.boolean()
})

export const attributeUpdateSchema = attributeSchema
  .omit({ path: true })
  .extend({ version: id })

export const attributeImportSchema = z.object({ sample: jsonRecord })

export const attributeImportFormSchema = z.object({ sample: jsonRecordText })

export const ruleCheckSchema = z.object({
  expressions: z.array(z.string()).min(1).max(maxFlagRules)
})

export const flagTestFormSchema = z.object({ data: jsonRecordText })

export const segmentSchema = z.object({
  key: flagKey,
  name,
  description,
  expression: requiredString('Rule')
})

export const segmentUpdateSchema = segmentSchema
  .omit({ key: true })
  .extend({ version: id })

const flagValueSchemas = {
  BOOLEAN: z.enum(['true', 'false']).transform(value => value === 'true'),
  STRING: z.string(),
  NUMBER: z.string()
    .trim()
    .refine(value => value !== '' && Number.isFinite(Number(value)), 'Enter a number')
    .transform(Number),
  JSON: z.string()
    .refine(isJsonObject, 'Enter a JSON object or array')
    .transform(value => JSON.parse(value))
}

export function flagFormSchema(type: FlagType) {
  const value = flagValueSchemas[type]
  return flagSchema
    .extend({
      rules: z.array(flagRuleSchema.extend({ expression: requiredString('Rule'), value })),
      fallback: z.discriminatedUnion('serve', [
        z.object({ serve: z.literal('default') }),
        z.object({ serve: z.literal('value'), id: z.string().optional(), value })
      ]),
      rollout: flagRolloutFormSchema
    })
    .refine(flag => !flag.ends_at || Date.parse(flag.ends_at) > (flag.starts_at ? Date.parse(flag.starts_at) : Date.now()), {
      message: 'Must be after the start',
      path: ['ends_at']
    })
}

export type ProjectInput = z.output<typeof projectSchema>
export type EnvironmentInput = z.output<typeof environmentSchema>
export type EnvironmentUpdateInput = z.output<typeof environmentUpdateSchema>
export type EnvironmentProtectionInput = z.output<typeof environmentProtectionSchema>
export type InvitationInput = z.output<typeof invitationSchema>
export type MemberRolesInput = z.output<typeof memberRolesSchema>
export type MemberRolesUpdateInput = z.output<typeof memberRolesUpdateSchema>
export type MemberPolicyInput = z.output<typeof memberPolicySchema>
export type MemberPolicyUpdateInput = z.output<typeof memberPolicyUpdateSchema>
export type MemberPolicyRemoveInput = z.output<typeof memberPolicyRemoveSchema>
export type RoleInput = z.output<typeof roleSchema>
export type RoleUpdateInput = z.output<typeof roleUpdateSchema>
export type PolicyInput = z.output<typeof policySchema>
export type PolicyUpdateInput = z.output<typeof policyUpdateSchema>
export type ApiKeyInput = z.output<typeof apiKeySchema>
export type FlagInput = z.output<typeof flagSchema>
export type FlagUpdateInput = z.output<typeof flagUpdateSchema>
export type FlagPatchInput = z.output<typeof flagPatchSchema>
export type FlagTagsInput = z.output<typeof flagTagsSchema>
export type FlagIdsInput = z.output<typeof flagIdsSchema>
export type FlagRestoreInput = z.output<typeof flagRestoreSchema>
export type FlagPromoteInput = z.output<typeof flagPromoteSchema>
export type FlagTestInput = z.output<typeof flagTestSchema>
export type FlagTestFormInput = z.output<typeof flagTestFormSchema>
export type FlagFormInput = z.output<ReturnType<typeof flagFormSchema>>
export type FlagRolloutInput = z.output<typeof flagRolloutSchema>
export type FlagRolloutFormInput = FlagFormInput['rollout']
export type RolloutStrategyInput = z.output<typeof rolloutStrategySchema>
export type RolloutStrategyUpdateInput = z.output<typeof rolloutStrategyUpdateSchema>
export type RolloutStrategyFormInput = z.output<typeof rolloutStrategyFormSchema>
export type RolloutStepFormInput = z.output<typeof rolloutStepFormSchema>
export type RolloutType = RolloutStrategyInput['type']
export type RolloutUnit = keyof typeof rolloutUnitMinutes
export type AttributeInput = z.output<typeof attributeSchema>
export type AttributeUpdateInput = z.output<typeof attributeUpdateSchema>
export type AttributeImportInput = z.output<typeof attributeImportSchema>
export type AttributeImportFormInput = z.output<typeof attributeImportFormSchema>
export type AttributeType = AttributeInput['type']
export type SegmentInput = z.output<typeof segmentSchema>
export type SegmentUpdateInput = z.output<typeof segmentUpdateSchema>
export type FlagType = FlagInput['type']
export type FlagValue = z.output<typeof flagRuleSchema>['value']
export type Statement = z.output<typeof statementSchema>
export type PolicyDocument = z.output<typeof policyDocumentSchema>
export type Effect = Statement['effect']
export type Action = 'project:read' | 'project:update' | 'project:delete'
  | 'environment:create' | 'environment:read' | 'environment:update' | 'environment:delete'
  | 'flag:create' | 'flag:update' | 'flag:delete'
  | 'change_request:approve'
  | 'member:invite' | 'member:remove'
  | 'attribute:manage'
  | 'rollout_strategy:manage'
  | 'segment:manage'
  | 'project_audit_log:read'

export interface Project {
  id: number
  key: string
  name: string
  description: string | null
  organization_id: number
  created_at: string
  updated_at: string | null
}

export interface Environment {
  id: number
  project_id: number
  key: string
  name: string
  description: string | null
  protected: boolean
  version: number
  created_at: string
  updated_at: string | null
}

export interface Flag {
  id: number
  environment_id: number
  key: string
  name: string
  description: string | null
  type: FlagType
  enabled: boolean
  tags: string[]
  temporary: boolean
  rules: FlagRule[]
  rollout: FlagRollout | null
  starts_at: string
  ends_at: string | null
  archived_at: string | null
  last_evaluated_at: string | null
  version: number
  created_at: string
  updated_at: string | null
}

export interface FlagRule {
  id: string
  expression: string | null
  value: FlagValue
}

export interface FlagFilter {
  q?: string
  tags: string[]
  archived: boolean
}

export interface FlagPair {
  source: Flag
  target: Flag | null
}

export interface FlagVersion {
  version: number
  name: string
  description: string | null
  rules: FlagRule[]
  rollout: FlagRollout | null
  starts_at: string
  ends_at: string | null
  created_by: string
  created_at: string
}

export type FlagTestReason = 'DISABLED' | 'NOT_STARTED' | 'ENDED' | 'NOT_IN_ROLLOUT' | 'NO_MATCH' | 'MATCHED'

export interface FlagRuleResult {
  id: string
  matched: boolean
  error: string | null
}

export interface FlagTest {
  reason: FlagTestReason
  rule_id: string | null
  value: FlagValue | null
  rules: FlagRuleResult[]
  rollout: RolloutTest | null
}

export interface RolloutStep {
  after_minutes: number
  percentage: number
}

export interface RolloutConfig {
  schema: 'v1'
  attribute: string
  percentage?: number
  steps?: RolloutStep[]
}

export interface FlagRollout {
  type: RolloutType
  config: RolloutConfig
  starts_at?: string
}

export interface RolloutTest {
  percentage: number
  bucket: number | null
  included: boolean
  error: string | null
}

export interface RolloutStrategy {
  id: number
  project_id: number
  name: string
  description: string | null
  type: RolloutType
  config: RolloutConfig
  version: number
  created_at: string
  updated_at: string | null
}

export interface ContextAttribute {
  id: number
  project_id: number
  path: string
  type: AttributeType
  description: string | null
  allowed_values: string[] | null
  identifier: boolean
  version: number
  created_at: string
  updated_at: string | null
}

export interface SkippedAttribute {
  path: string
  reason: string
}

export interface AttributeImport {
  added: ContextAttribute[]
  skipped: SkippedAttribute[]
}

export interface FlagRef {
  id: number
  key: string
  name: string
  environment_id: number
  environment_key: string
}

export interface Segment {
  id: number
  project_id: number
  key: string
  name: string
  description: string | null
  expression: string
  version: number
  created_at: string
  updated_at: string | null
}

export type RuleWarningCode = 'UNKNOWN_ATTRIBUTE' | 'WRONG_TYPE' | 'UNEXPECTED_VALUE' | 'UNKNOWN_SEGMENT'

export interface RuleWarning {
  code: RuleWarningCode
  path: string
  message: string
}

export interface RuleCheck {
  error: string | null
  warnings: RuleWarning[]
}

export interface Invitation {
  id: number
  project_id: number
  email: string
  role_id: number
  role: string
  invited_by: string
  expires_at: string
  created_at: string
}

export interface CreatedInvitation extends Invitation {
  email_sent: boolean
}

export interface ProjectAccess {
  project_id: number
  owner: boolean
  roles: string[]
  statements: Statement[]
}

export interface ActionInfo {
  id: number
  name: Action
  description: string
  resource_type: 'PROJECT' | 'ENVIRONMENT'
}

export interface RoleRef {
  id: number
  name: string
}

export interface PolicyRef {
  id: number
  name: string
}

export interface Role {
  id: number
  project_id: number | null
  name: string
  description: string | null
  policies: PolicyRef[]
  version: number
  created_at: string
  updated_at: string | null
}

export interface Policy {
  id: number
  project_id: number | null
  name: string
  description: string | null
  document: PolicyDocument
  version: number
  created_at: string
  updated_at: string | null
}

export interface Member {
  user_id: number
  name: string
  email: string
  image: string
  roles: RoleRef[]
  policy: PolicyDocument | null
  version: number
  joined_at: string
}

export interface ApiKeyScope {
  action_id: number
  action: Action
}

export interface ApiKey {
  id: number
  project_id: number
  name: string
  key_prefix: string
  scopes: ApiKeyScope[]
  created_by: string
  last_used_at: string | null
  expires_at: string | null
  created_at: string
}

export interface CreatedApiKey extends ApiKey {
  key: string
}
