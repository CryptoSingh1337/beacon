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
