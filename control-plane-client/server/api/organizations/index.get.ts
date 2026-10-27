export default defineEventHandler(async (event) => {
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<OrganizationWithRole>>(event, '/organizations', { method: 'GET', query })
})
