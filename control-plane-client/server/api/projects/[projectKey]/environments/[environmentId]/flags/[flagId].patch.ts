export default defineEventHandler(async (event) => {
  const { projectKey, environmentId, flagId } = await getValidatedRouterParams(event, flagParamsSchema.parse)
  const body = await readValidatedBody(event, flagToggleSchema.parse)
  return beaconSessionFetch<Flag>(event, `/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'PATCH', body })
})
