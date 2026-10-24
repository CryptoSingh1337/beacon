export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  const query = await getValidatedQuery(event, permissionIdsQuerySchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/permissions`, { method: 'DELETE', query })
})
