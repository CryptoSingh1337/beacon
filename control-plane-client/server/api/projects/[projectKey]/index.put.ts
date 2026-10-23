export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, projectSchema.parse)
  return beaconSessionFetch<Project>(event, `/projects/${projectKey}`, { method: 'PUT', body })
})
