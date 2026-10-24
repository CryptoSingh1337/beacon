export default defineEventHandler(async (event) => {
  return beaconSessionFetch<PermissionInfo[]>(event, '/permissions', { method: 'GET' })
})
