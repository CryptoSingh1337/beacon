export default defineNitroPlugin(() => {
  sessionHooks.hook('fetch', async (session, event) => {
    if (session.secure) {
      session.user = await fetchSessionUser(event)
    }
  })
})
