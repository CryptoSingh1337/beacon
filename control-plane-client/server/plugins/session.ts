import type { H3Event } from 'h3'

export default defineNitroPlugin(() => {
  sessionHooks.hook('fetch', async (session, event) => {
    if (session.secure) {
      session.user = await fetchSessionUser(event as unknown as H3Event)
    }
  })
})
