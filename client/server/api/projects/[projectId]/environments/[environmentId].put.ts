export default defineEventHandler(async (event) => {
  const { projectId, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const body = await readValidatedBody(event, environmentSchema.parse)
  return beaconSessionFetch<Environment>(event, `/projects/${projectId}/environments/${environmentId}`, { method: 'PUT', body })
})
