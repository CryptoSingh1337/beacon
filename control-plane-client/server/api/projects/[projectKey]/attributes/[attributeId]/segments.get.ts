export default defineEventHandler(async (event) => {
  const { projectKey, attributeId } = await getValidatedRouterParams(event, attributeParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<Segment>>(event, `/projects/${projectKey}/attributes/${attributeId}/segments`, { method: 'GET', query })
})
