export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  return beaconSessionFetch<string[]>(event, `/projects/${projectKey}/environments/${environmentId}/flag-tags`, { method: 'GET' })
})
