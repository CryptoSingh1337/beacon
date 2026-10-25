export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  return beaconSessionFetch<Flag[]>(event, `/projects/${projectKey}/environments/${environmentId}/flags`, { method: 'GET' })
})
