export default defineEventHandler(async (event) => {
  const { projectKey, environmentId, flagId } = await getValidatedRouterParams(event, flagParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<FlagVersion>>(event, `/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/versions`, { method: 'GET', query })
})
