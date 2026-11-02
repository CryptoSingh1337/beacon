export default defineEventHandler(async (event) => {
  const { projectKey, attributeId } = await getValidatedRouterParams(event, attributeParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<AttributeFlag>>(event, `/projects/${projectKey}/attributes/${attributeId}/flags`, { method: 'GET', query })
})
