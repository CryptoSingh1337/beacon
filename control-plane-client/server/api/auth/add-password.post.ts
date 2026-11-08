export default defineEventHandler(async (event) => {
  const { email } = await fetchSessionUser(event)
  await beaconFetch(event, '/forgot-password', { body: { email } })
})
