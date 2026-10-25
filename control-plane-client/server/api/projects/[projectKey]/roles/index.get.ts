export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Role[]>(event, `/projects/${projectKey}/roles`, { method: 'GET' })
})
