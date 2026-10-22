import { z } from 'zod'

const id = z.coerce.number().int().positive()

export const projectParamsSchema = z.object({
  projectId: id
})

export const environmentParamsSchema = z.object({
  projectId: id,
  environmentId: id
})

export const invitationParamsSchema = z.object({
  projectId: id,
  invitationId: id
})
