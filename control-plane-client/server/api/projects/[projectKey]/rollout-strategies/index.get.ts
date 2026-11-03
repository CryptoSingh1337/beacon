export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<RolloutStrategy>>(event, `/projects/${projectKey}/rollout-strategies`, { method: 'GET', query })
})
