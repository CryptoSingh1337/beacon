export default defineEventHandler(async (event) => {
  const { projectKey, apiKeyId } = await getValidatedRouterParams(event, apiKeyParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/api-keys/${apiKeyId}`, { method: 'DELETE' })
})
