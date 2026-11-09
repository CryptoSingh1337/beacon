export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const query = await getValidatedQuery(event, changeRequestListQuerySchema.parse)
  return beaconSessionFetch<Page<ChangeRequest>>(event, `/projects/${projectKey}/change-requests`, { method: 'GET', query })
})
