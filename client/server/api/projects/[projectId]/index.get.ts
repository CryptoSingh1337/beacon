export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Project>(event, `/projects/${projectId}`, { method: 'GET' })
})
