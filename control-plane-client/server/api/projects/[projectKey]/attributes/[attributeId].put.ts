export default defineEventHandler(async (event) => {
  const { projectKey, attributeId } = await getValidatedRouterParams(event, attributeParamsSchema.parse)
  const body = await readValidatedBody(event, attributeUpdateSchema.parse)
  return beaconSessionFetch<ContextAttribute>(event, `/projects/${projectKey}/attributes/${attributeId}`, { method: 'PUT', body })
})
