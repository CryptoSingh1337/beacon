import { z } from 'zod'

const id = z.coerce.number().int().positive()
const key = z.string().regex(projectKeyPattern)

export const projectParamsSchema = z.object({
  projectKey: key
})

export const environmentParamsSchema = z.object({
  projectKey: key,
  environmentId: id
})

export const invitationParamsSchema = z.object({
  projectKey: key,
  invitationId: id
})

export const memberParamsSchema = z.object({
  projectKey: key,
  userId: id
})

export const memberEnvironmentParamsSchema = z.object({
  projectKey: key,
  userId: id,
  environmentId: id
})

export const apiKeyParamsSchema = z.object({
  projectKey: key,
  apiKeyId: id
})

export const userApiKeyParamsSchema = z.object({
  apiKeyId: id
})

export const permissionIdsQuerySchema = z.object({
  permission_ids: z.preprocess(value => [value].flat(), z.array(id).min(1))
})
