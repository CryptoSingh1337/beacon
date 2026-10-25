export default defineEventHandler(async (event) => {
  return beaconSessionFetch<ActionInfo[]>(event, '/actions', { method: 'GET' })
})
