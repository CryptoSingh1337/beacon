export default defineEventHandler(async (event) => {
  const { projectKey, segmentId } = await getValidatedRouterParams(event, segmentParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<FlagRef>>(event, `/projects/${projectKey}/segments/${segmentId}/flags`, { method: 'GET', query })
})
