export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const body = await readValidatedBody(event, flagSchema.parse)
  return beaconSessionFetch<Flag>(event, `/projects/${projectKey}/environments/${environmentId}/flags`, { body })
})
