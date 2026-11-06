export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const body = await readValidatedBody(event, environmentUpdateSchema.parse)
  return beaconSessionFetch<Environment>(event, `/projects/${projectKey}/environments/${environmentId}`, { method: 'PUT', body })
})
