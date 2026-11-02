export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, attributeSchema.parse)
  return beaconSessionFetch<ContextAttribute>(event, `/projects/${projectKey}/attributes`, { body })
})
