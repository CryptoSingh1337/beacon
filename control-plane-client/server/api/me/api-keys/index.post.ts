export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, userApiKeySchema.parse)
  setResponseHeader(event, 'Cache-Control', 'no-store')
  return beaconSessionFetch<CreatedUserApiKey>(event, '/me/api-keys', { body })
})
