import { z } from 'zod'
import { email, requiredString } from './validation'

const name = requiredString('Name')
  .pipe(z.string().max(255, 'Name must be at most 255 characters'))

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

const effect = z.enum(['ALLOW', 'DENY'])

export const overridesSchema = z.object({
  overrides: z.array(z.object({
    permission_id: z.number().int().positive(),
    effect
  })).min(1)
})

export type ProjectInput = z.output<typeof projectSchema>
export type EnvironmentInput = z.output<typeof environmentSchema>
export type InvitationInput = z.output<typeof invitationSchema>
export type MemberRoleInput = z.output<typeof memberRoleSchema>
export type OverridesInput = z.output<typeof overridesSchema>
export type Role = z.output<typeof role>
export type Effect = z.output<typeof effect>
export type Permission = 'project:read' | 'project:update' | 'project:delete'
  | 'environment:create' | 'environment:update' | 'environment:delete'
  | 'member:invite' | 'member:update' | 'member:remove'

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
}

export interface PermissionInfo {
  id: number
  name: Permission
  description: string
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
  joined_at: string
}
