import { z } from 'zod'

const id = z.coerce.number().int().positive()
const key = z.string().regex(keyPattern)

export const projectParamsSchema = z.object({
  projectKey: key
})

export const environmentParamsSchema = z.object({
  projectKey: key,
  environmentId: id
})

export const flagParamsSchema = z.object({
  projectKey: key,
  environmentId: id,
  flagId: id
})

export const flagVersionParamsSchema = flagParamsSchema.extend({
  version: id
})

export const invitationParamsSchema = z.object({
  projectKey: key,
  invitationId: id
})

export const memberParamsSchema = z.object({
  projectKey: key,
  userId: id
})

export const roleParamsSchema = z.object({
  projectKey: key,
  roleId: id
})

export const policyParamsSchema = z.object({
  projectKey: key,
  policyId: id
})

export const apiKeyParamsSchema = z.object({
  projectKey: key,
  apiKeyId: id
})

export const attributeParamsSchema = z.object({
  projectKey: key,
  attributeId: id
})

export const rolloutStrategyParamsSchema = z.object({
  projectKey: key,
  strategyId: id
})

export const segmentParamsSchema = z.object({
  projectKey: key,
  segmentId: id
})

export const changeRequestParamsSchema = z.object({
  projectKey: key,
  changeRequestId: id
})

export const userApiKeyParamsSchema = z.object({
  apiKeyId: id
})

export const oauthGrantParamsSchema = z.object({
  grantId: id
})

export const organizationParamsSchema = z.object({
  orgKey: key
})

export const organizationMemberParamsSchema = z.object({
  orgKey: key,
  userId: id
})

export const organizationInvitationParamsSchema = z.object({
  orgKey: key,
  invitationId: id
})

export const pageQuerySchema = z.object({
  cursor: z.coerce.number().int().nonnegative().optional(),
  limit: z.coerce.number().int().nonnegative().optional()
})

export const flagCompareQuerySchema = pageQuerySchema.extend({
  source_environment_id: id,
  differs: z.enum(['true', 'false']).optional()
})

export const changeRequestListQuerySchema = pageQuerySchema.extend({
  status: z.enum(changeRequestStatuses).optional(),
  environment_id: id.optional()
})

export const flagListQuerySchema = pageQuerySchema.extend({
  q: z.string().max(255).optional(),
  tag: z.union([z.string(), z.array(z.string())]).transform(tag => [tag].flat()).optional(),
  archived: z.enum(['true']).optional()
})
