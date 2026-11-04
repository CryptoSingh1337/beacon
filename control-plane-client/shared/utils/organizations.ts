import { z } from 'zod'
import { projectSchema } from './projects'
import { email } from './validation'

export const organizationRoles = ['OWNER', 'ADMIN', 'MEMBER'] as const

const role = z.enum(organizationRoles, { error: 'Choose a role' })

export const organizationSchema = z.object({
  name: projectSchema.shape.name
})

export const organizationInvitationSchema = z.object({
  email,
  role
})

export const organizationMemberRoleSchema = z.object({
  role
})

export type OrganizationRole = typeof organizationRoles[number]
export type OrganizationInput = z.output<typeof organizationSchema>
export type OrganizationInvitationInput = z.output<typeof organizationInvitationSchema>
export type OrganizationMemberRoleInput = z.output<typeof organizationMemberRoleSchema>
export type OrganizationAction = 'organization:read' | 'organization:update' | 'organization:delete'
  | 'organization_member:manage' | 'organization_audit_log:read' | 'project:create'

export interface Organization {
  id: number
  key: string
  name: string
  created_at: string
  updated_at: string | null
}

export interface OrganizationWithRole extends Organization {
  role: OrganizationRole
}

export interface OrganizationMember {
  user_id: number
  name: string
  email: string
  image: string
  role: OrganizationRole
  joined_at: string
}

export interface OrganizationInvitation {
  id: number
  organization_id: number
  email: string
  role: OrganizationRole
  invited_by: string
  expires_at: string
  created_at: string
}

export interface CreatedOrganizationInvitation extends OrganizationInvitation {
  email_sent: boolean
}
