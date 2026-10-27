import type { H3Event } from 'h3'

export async function verifyTurnstile(event: H3Event) {
  const token = getRequestHeader(event, 'turnstile-token')
  if (!token) {
    throw createError({ statusCode: 400, message: 'Complete the security check' })
  }

  const { success } = await verifyTurnstileToken(token, event).catch(() => {
    throw createError({ statusCode: 502, message: 'The security check is unavailable. Please try again.' })
  })
  if (!success) {
    throw createError({ statusCode: 400, message: 'The security check failed. Please try again.' })
  }
}
