export default defineEventHandler(async (event) => {
  const { projectKey, strategyId } = await getValidatedRouterParams(event, rolloutStrategyParamsSchema.parse)
  const body = await readValidatedBody(event, rolloutStrategyUpdateSchema.parse)
  return beaconSessionFetch<RolloutStrategy>(event, `/projects/${projectKey}/rollout-strategies/${strategyId}`, { method: 'PUT', body })
})
