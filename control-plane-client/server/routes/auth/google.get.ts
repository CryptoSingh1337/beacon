import type { H3Event } from 'h3'
import type { RequestEvent } from 'nuxt/server'
import { sendRedirect } from 'nuxt/server'

function redirectToLogin(event: RequestEvent, message: string) {
  return sendRedirect(event, `/login?error=${encodeURIComponent(message)}`)
}

export default defineOAuthGoogleEventHandler({
  config: {
    scope: ['openid', 'email', 'profile']
  },
  async onSuccess(event, { tokens }) {
    let twoFactor: boolean
    try {
      twoFactor = await startBeaconSession(event as unknown as H3Event, '/sign-in/google', { id_token: tokens.id_token })
    } catch (error) {
      return redirectToLogin(event, (error as Error).message)
    }
    return sendRedirect(event, twoFactor ? '/two-factor' : '/dashboard')
  },
  onError(event) {
    return redirectToLogin(event, 'Google sign-in failed')
  }
})
