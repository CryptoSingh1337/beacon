export default defineEventHandler(async (event) => {
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<OAuthGrant>>(event, '/me/oauth-grants', { method: 'GET', query })
})
