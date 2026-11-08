export default defineEventHandler(async (event) => {
  const { grantId } = await getValidatedRouterParams(event, oauthGrantParamsSchema.parse)
  await beaconSessionFetch(event, `/me/oauth-grants/${grantId}`, { method: 'DELETE' })
})
