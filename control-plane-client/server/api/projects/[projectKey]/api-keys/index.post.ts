export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, apiKeySchema.parse)
  return beaconSessionFetch<CreatedApiKey>(event, `/projects/${projectKey}/api-keys`, { body })
})
