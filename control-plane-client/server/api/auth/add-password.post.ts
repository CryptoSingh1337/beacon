export default defineEventHandler(async (event) => {
  const { user } = await requireUserSession(event)
  await beaconFetch(event, '/forgot-password', { body: { email: user.email } })
})
