import { z } from 'zod'
import { requiredString } from './validation'

const name = requiredString('Name')
  .pipe(z.string().max(255, 'Name must be at most 255 characters'))

const description = z.string()
  .trim()
  .optional()
  .transform(value => value || undefined)

export const projectSchema = z.object({
  name,
  description
})

export const environmentSchema = z.object({
  name,
  description
})

export type ProjectInput = z.output<typeof projectSchema>
export type EnvironmentInput = z.output<typeof environmentSchema>

export interface Project {
  id: number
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
