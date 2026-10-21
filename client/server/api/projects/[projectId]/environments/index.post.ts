export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, environmentSchema.parse)
  return beaconSessionFetch<Environment>(event, `/projects/${projectId}/environments`, { body })
})
