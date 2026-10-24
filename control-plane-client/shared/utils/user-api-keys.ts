import type { z } from 'zod'
import { apiKeySchema } from './projects'

export const userApiKeySchema = apiKeySchema.omit({ permission_ids: true })

export type UserApiKeyInput = z.output<typeof userApiKeySchema>

export interface UserApiKey {
  id: number
  name: string
  key_prefix: string
  last_used_at: string | null
  expires_at: string | null
  created_at: string
}

export interface CreatedUserApiKey extends UserApiKey {
  key: string
}
