export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const query = await getValidatedQuery(event, flagListQuerySchema.parse)
  return beaconSessionFetch<Page<Flag>>(event, `/projects/${projectKey}/environments/${environmentId}/flags`, { method: 'GET', query })
})
