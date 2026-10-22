export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<ProjectAccess>(event, `/projects/${projectId}/access`, { method: 'GET' })
})
