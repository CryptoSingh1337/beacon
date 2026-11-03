export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const query = await getValidatedQuery(event, flagCompareQuerySchema.parse)
  return beaconSessionFetch<Page<FlagPair>>(event, `/projects/${projectKey}/environments/${environmentId}/flags/compare`, { method: 'GET', query })
})
