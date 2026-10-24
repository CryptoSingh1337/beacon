export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, userApiKeySchema.parse)
  return beaconSessionFetch<CreatedUserApiKey>(event, '/me/api-keys', { body })
})
