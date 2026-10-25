export default defineEventHandler(async (event) => {
  const { projectKey, userId, environmentId } = await getValidatedRouterParams(event, memberEnvironmentParamsSchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/environments/${environmentId}`, { method: 'DELETE' })
})
