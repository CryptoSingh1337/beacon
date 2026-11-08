export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, oauthAuthorizeSchema.parse)
  return beaconSessionFetch<OAuthAuthorized>(event, '/oauth/authorize', { body })
})
