export default defineEventHandler(async (event) => {
  return beaconSessionFetch<TotpStatus>(event, '/me/totp', { method: 'GET' })
})
