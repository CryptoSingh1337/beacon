export default defineEventHandler(async (event) => {
  const { projectKey, strategyId } = await getValidatedRouterParams(event, rolloutStrategyParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/rollout-strategies/${strategyId}`, { method: 'DELETE' })
})
