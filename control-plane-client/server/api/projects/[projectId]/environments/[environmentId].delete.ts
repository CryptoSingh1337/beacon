export default defineEventHandler(async (event) => {
  const { projectId, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectId}/environments/${environmentId}`, { method: 'DELETE' })
})
