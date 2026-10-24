export default defineEventHandler(async (event) => {
  return beaconSessionFetch<UserApiKey[]>(event, '/me/api-keys', { method: 'GET' })
})
