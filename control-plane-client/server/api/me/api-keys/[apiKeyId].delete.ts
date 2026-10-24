export default defineEventHandler(async (event) => {
  const { apiKeyId } = await getValidatedRouterParams(event, userApiKeyParamsSchema.parse)
  await beaconSessionFetch(event, `/me/api-keys/${apiKeyId}`, { method: 'DELETE' })
})
