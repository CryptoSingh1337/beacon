export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, rolloutStrategySchema.parse)
  return beaconSessionFetch<RolloutStrategy>(event, `/projects/${projectKey}/rollout-strategies`, { body })
})
