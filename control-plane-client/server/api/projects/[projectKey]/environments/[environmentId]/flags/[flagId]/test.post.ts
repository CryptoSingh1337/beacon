export default defineEventHandler(async (event) => {
  const { projectKey, environmentId, flagId } = await getValidatedRouterParams(event, flagParamsSchema.parse)
  const body = await readValidatedBody(event, flagTestSchema.parse)
  return beaconSessionFetch<FlagTest>(event, `/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/test`, { method: 'POST', body })
})
