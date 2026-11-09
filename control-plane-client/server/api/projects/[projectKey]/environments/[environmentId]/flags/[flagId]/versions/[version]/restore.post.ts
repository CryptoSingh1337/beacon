export default defineEventHandler(async (event) => {
  const { projectKey, environmentId, flagId, version } = await getValidatedRouterParams(event, flagVersionParamsSchema.parse)
  const body = await readValidatedBody(event, flagRestoreSchema.parse)
  return beaconSessionFetch<Flag | ChangeRequest>(event, `/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/versions/${version}/restore`, { method: 'POST', body })
})
