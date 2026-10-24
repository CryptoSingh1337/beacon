export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Member[]>(event, `/projects/${projectKey}/members`, { method: 'GET' })
})
