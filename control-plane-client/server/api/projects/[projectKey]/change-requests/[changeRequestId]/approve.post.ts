export default defineEventHandler(async (event) => {
  const { projectKey, changeRequestId } = await getValidatedRouterParams(event, changeRequestParamsSchema.parse)
  return beaconSessionFetch<ChangeRequest>(event, `/projects/${projectKey}/change-requests/${changeRequestId}/approve`, { method: 'POST' })
})
