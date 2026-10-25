import { z } from 'zod'
import { email, requiredString } from './validation'

const name = requiredString('Name')
  .refine(value => [...value].length <= 255, 'Name must be at most 255 characters')

const description = z.string()
  .trim()
  .optional()
  .transform(value => value || undefined)

const id = z.number().int().positive()

export const projectKeyPattern = /^[\w-]{22}$/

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

export const memberRolesSchema = z.object({
  role_ids: z.array(id).min(1, 'Choose at least one role')
})

const statementSchema = z.object({
  effect: z.enum(['ALLOW', 'DENY']),
  actions: z.array(z.string())
    .min(1, 'Choose at least one action')
    .max(20, 'Choose at most 20 actions')
    .refine(actions => actions.every(action => action.length <= 128 && actionPattern.test(action)), 'Use action names such as flag:create, or patterns such as flag:*'),
  resources: z.array(z.string())
    .min(1, 'Choose at least one resource')
    .max(20, 'Choose at most 20 resources')
    .refine(resources => resources.every(resource => resource.length <= 160 && resourcePattern.test(resource)), 'Use resources such as project/* or project/*/environment/production')
})

const policyDocumentSchema = z.object({
  schema: z.literal('v1'),
  statements: z.array(statementSchema)
    .min(1, 'Add at least one statement')
    .max(20, 'Add at most 20 statements')
})

export const memberPolicySchema = z.object({
  document: policyDocumentSchema
})

export const roleSchema = z.object({
  name,
  description,
  policy_ids: z.array(id)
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

export type ProjectInput = z.output<typeof projectSchema>
export type EnvironmentInput = z.output<typeof environmentSchema>
export type InvitationInput = z.output<typeof invitationSchema>
export type MemberRolesInput = z.output<typeof memberRolesSchema>
export type MemberPolicyInput = z.output<typeof memberPolicySchema>
export type RoleInput = z.output<typeof roleSchema>
export type PolicyInput = z.output<typeof policySchema>
export type PolicyUpdateInput = z.output<typeof policyUpdateSchema>
export type ApiKeyInput = z.output<typeof apiKeySchema>
export type Statement = z.output<typeof statementSchema>
export type PolicyDocument = z.output<typeof policyDocumentSchema>
export type Effect = Statement['effect']
export type Action = 'project:read' | 'project:update' | 'project:delete'
  | 'environment:create' | 'environment:read' | 'environment:update' | 'environment:delete'
  | 'flag:create' | 'flag:update' | 'flag:delete'
  | 'member:invite' | 'member:remove'
  | 'api_key:read' | 'api_key:create' | 'api_key:revoke'

export interface Project {
  id: number
  key: string
  name: string
  description: string | null
  created_at: string
  updated_at: string | null
}

export interface Environment {
  id: number
  project_id: number
  key: string
  name: string
  description: string | null
  created_at: string
  updated_at: string | null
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
