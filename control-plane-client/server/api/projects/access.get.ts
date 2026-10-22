export default defineEventHandler(async (event) => {
  return beaconSessionFetch<ProjectAccess[]>(event, '/projects/access', { method: 'GET' })
})
