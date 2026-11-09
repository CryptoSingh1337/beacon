export default defineEventHandler(async (event) => {
  const { projectKey, environmentId, flagId } = await getValidatedRouterParams(event, flagParamsSchema.parse)
  const body = await readValidatedBody(event, flagUpdateSchema.parse)
  return beaconSessionFetch<Flag | ChangeRequest>(event, `/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'PUT', body })
})
