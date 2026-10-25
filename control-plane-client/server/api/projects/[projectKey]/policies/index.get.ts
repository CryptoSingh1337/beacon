export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Policy[]>(event, `/projects/${projectKey}/policies`, { method: 'GET' })
})
