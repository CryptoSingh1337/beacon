export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Environment[]>(event, `/projects/${projectKey}/environments`, { method: 'GET' })
})
