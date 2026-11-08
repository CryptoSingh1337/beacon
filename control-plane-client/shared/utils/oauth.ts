import { z } from 'zod'

export const oauthAuthorizationSchema = z.object({
  client_id: z.string().min(1),
  redirect_uri: z.string().min(1),
  response_type: z.string().optional(),
  code_challenge: z.string().optional(),
  code_challenge_method: z.string().optional(),
  resource: z.string().optional()
})

export const oauthAuthorizeSchema = oauthAuthorizationSchema.extend({
  state: z.string().optional()
})

export type OAuthAuthorizationQuery = z.output<typeof oauthAuthorizationSchema>

export type OAuthAuthorizeInput = z.output<typeof oauthAuthorizeSchema>

export interface OAuthAuthorization {
  client_id: string
  client_name: string
  redirect_uri: string
}

export interface OAuthAuthorized {
  redirect_to: string
}

export function redirectHost(redirectUri: string) {
  return new URL(redirectUri).host
}

export interface OAuthGrant {
  id: number
  client_id: string
  client_name: string
  redirect_uri: string
  last_used_at: string | null
  created_at: string
}
