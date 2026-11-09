export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const body = await readValidatedBody(event, flagPromoteSchema.parse)
  return beaconSessionFetch<Flag[] | ChangeRequest>(event, `/projects/${projectKey}/environments/${environmentId}/flags/promote`, { method: 'POST', body })
})
