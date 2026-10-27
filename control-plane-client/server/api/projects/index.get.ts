export default defineEventHandler(async (event) => {
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<Project>>(event, '/projects', { method: 'GET', query })
})
