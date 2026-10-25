export default defineEventHandler(async (event) => {
  const { projectKey, policyId } = await getValidatedRouterParams(event, policyParamsSchema.parse)
  const body = await readValidatedBody(event, policyUpdateSchema.parse)
  return beaconSessionFetch<Policy>(event, `/projects/${projectKey}/policies/${policyId}`, { method: 'PUT', body })
})
