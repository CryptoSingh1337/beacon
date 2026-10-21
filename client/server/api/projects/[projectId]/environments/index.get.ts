export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Environment[]>(event, `/projects/${projectId}/environments`, { method: 'GET' })
})
