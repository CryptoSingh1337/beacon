export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/environments/${environmentId}`, { method: 'DELETE' })
})
