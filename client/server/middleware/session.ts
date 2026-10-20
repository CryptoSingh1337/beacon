import type { H3Event } from 'h3'

function forwardSessionCookie(event: H3Event, name: string) {
  const sessionCookie = splitCookiesString(getResponseHeader(event, 'set-cookie') as string | string[])
    .find(cookie => cookie.startsWith(`${name}=`))
  if (!sessionCookie) {
    return
  }

  const otherCookies = (getRequestHeader(event, 'cookie') ?? '').split(/;\s*/).filter(cookie => !cookie.startsWith(`${name}=`))
  event.node.req.headers.cookie = [...otherCookies, sessionCookie.split(';')[0]].join('; ')
}

export default defineEventHandler(async (event) => {
  const { name } = useRuntimeConfig(event).session
  if (!getRequestHeader(event, 'accept')?.includes('text/html') || !getCookie(event, name)) {
    return
  }

  const { secure } = await getUserSession(event)
  if (!secure || !isTokenExpired(secure.accessToken)) {
    return
  }

  await refreshBeaconSession(event, secure.refreshToken).catch(() => {})
  forwardSessionCookie(event, name)
})
