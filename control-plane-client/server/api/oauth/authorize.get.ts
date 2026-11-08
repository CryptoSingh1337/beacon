export default defineEventHandler(async (event) => {
  const query = await getValidatedQuery(event, oauthAuthorizationSchema.parse)
  return beaconSessionFetch<OAuthAuthorization>(event, '/oauth/authorize', { method: 'GET', query })
})
