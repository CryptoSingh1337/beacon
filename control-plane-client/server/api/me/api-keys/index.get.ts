export default defineEventHandler(async (event) => {
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<UserApiKey>>(event, '/me/api-keys', { method: 'GET', query })
})
