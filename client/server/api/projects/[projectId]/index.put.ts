export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, projectSchema.parse)
  return beaconSessionFetch<Project>(event, `/projects/${projectId}`, { method: 'PUT', body })
})
