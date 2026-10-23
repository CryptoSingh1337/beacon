export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, environmentSchema.parse)
  return beaconSessionFetch<Environment>(event, `/projects/${projectKey}/environments`, { body })
})
