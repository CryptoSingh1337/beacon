export default defineEventHandler(async (event) => {
  const { projectKey, userId, environmentId } = await getValidatedRouterParams(event, memberEnvironmentParamsSchema.parse)
  const query = await getValidatedQuery(event, permissionIdsQuerySchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/environments/${environmentId}/permissions`, { method: 'DELETE', query })
})
