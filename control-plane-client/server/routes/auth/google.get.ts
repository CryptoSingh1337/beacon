import type { H3Event } from 'h3'

function redirectToLogin(event: H3Event, message: string) {
  return sendRedirect(event, `/login?error=${encodeURIComponent(message)}`)
}

export default defineOAuthGoogleEventHandler({
  config: {
    scope: ['openid', 'email', 'profile']
  },
  async onSuccess(event, { tokens }) {
    let twoFactor: boolean
    try {
      ({ twoFactor } = await startBeaconSession(event, '/sign-in/google', { id_token: tokens.id_token }))
    } catch (error) {
      return redirectToLogin(event, (error as Error).message)
    }
    return sendRedirect(event, twoFactor ? '/two-factor' : '/dashboard')
  },
  onError(event) {
    return redirectToLogin(event, 'Google sign-in failed')
  }
})
