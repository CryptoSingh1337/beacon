export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<ApiKey[]>(event, `/projects/${projectKey}/api-keys`, { method: 'GET' })
})
