export default defineEventHandler(async (event) => {
  const { projectKey, environmentId, flagId } = await getValidatedRouterParams(event, flagParamsSchema.parse)
  return beaconSessionFetch<ChangeRequest | undefined>(event, `/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'DELETE' })
})
