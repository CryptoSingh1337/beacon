export default defineEventHandler(async (event) => {
  return beaconSessionFetch<Project[]>(event, '/projects', { method: 'GET' })
})
