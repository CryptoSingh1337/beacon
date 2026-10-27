export default defineEventHandler(async (event) => {
  return beaconSessionFetch<OrganizationWithRole[]>(event, '/organizations', { method: 'GET' })
})
