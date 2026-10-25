export default defineEventHandler(async (event) => {
  const { projectKey, policyId } = await getValidatedRouterParams(event, policyParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/policies/${policyId}`, { method: 'DELETE' })
})
