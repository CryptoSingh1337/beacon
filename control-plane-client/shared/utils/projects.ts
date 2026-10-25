import { z } from 'zod'
import { email, requiredString } from './validation'

const name = requiredString('Name')
  .refine(value => [...value].length <= 255, 'Name must be at most 255 characters')

const description = z.string()
  .trim()
  .optional()
  .transform(value => value || undefined)

export const projectKeyPattern = /^[\w-]{22}$/

export const projectSchema = z.object({
  name,
  description
})

export const environmentSchema = z.object({
  name,
  description
})

const role = z.enum(['OWNER', 'EDITOR', 'VIEWER'], { error: 'Choose a role' })

export const roles = role.options

export const roleDetails: Record<Role, { label: string, description: string }> = {
  OWNER: { label: 'Owner', description: 'Full control of the project, including deleting it' },
  EDITOR: { label: 'Editor', description: 'Creates and edits environments' },
  VIEWER: { label: 'Viewer', description: 'Reads the project and its environments' }
}

export const invitationSchema = z.object({
  email,
  role
})

export const acceptInvitationSchema = z.object({
  token: requiredString('Token')
})

export const memberRoleSchema = z.object({
  role
})

const environmentRole = z.enum(['EDITOR', 'VIEWER'], { error: 'Choose a role' })

export const environmentRoles = environmentRole.options

export const environmentRoleSchema = z.object({
  role: environmentRole
})

const effect = z.enum(['ALLOW', 'DENY'])

const permissionId = z.number().int().positive()

export const overridesSchema = z.object({
  overrides: z.array(z.object({
    permission_id: permissionId,
    effect
  })).min(1)
})

export const apiKeySchema = z.object({
  name,
  permission_ids: z.array(permissionId).min(1, 'Choose at least one permission'),
  expires_at: z.iso.datetime().optional()
})

export type ProjectInput = z.output<typeof projectSchema>
export type EnvironmentInput = z.output<typeof environmentSchema>
export type InvitationInput = z.output<typeof invitationSchema>
export type MemberRoleInput = z.output<typeof memberRoleSchema>
export type EnvironmentRoleInput = z.output<typeof environmentRoleSchema>
export type OverridesInput = z.output<typeof overridesSchema>
export type ApiKeyInput = z.output<typeof apiKeySchema>
export type Role = z.output<typeof role>
export type EnvironmentRole = z.output<typeof environmentRole>
export type Effect = z.output<typeof effect>
export type Permission = 'project:read' | 'project:update' | 'project:delete'
  | 'environment:create' | 'environment:update' | 'environment:delete'
  | 'member:invite' | 'member:update' | 'member:remove'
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
  role: Role
  invited_by: string
  expires_at: string
  created_at: string
}

export interface CreatedInvitation extends Invitation {
  email_sent: boolean
}

export interface ProjectAccess {
  project_id: number
  role: Role
  permissions: Permission[]
  environments: EnvironmentAccess[]
}

export interface EnvironmentAccess {
  environment_id: number
  role: Role
  permissions: Permission[]
}

export interface PermissionInfo {
  id: number
  name: Permission
  description: string
  subject_type: 'PROJECT' | 'ENVIRONMENT'
}

export interface PermissionOverride {
  permission_id: number
  permission: Permission
  effect: Effect
}

export interface Member {
  user_id: number
  name: string
  email: string
  image: string
  role: Role
  overrides: PermissionOverride[]
  environments: MemberEnvironment[]
  joined_at: string
}

export interface MemberEnvironment {
  environment_id: number
  role: EnvironmentRole | null
  overrides: PermissionOverride[]
}

export interface ApiKeyScope {
  permission_id: number
  permission: Permission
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
