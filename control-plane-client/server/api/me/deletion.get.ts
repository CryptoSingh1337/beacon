export default defineEventHandler(async (event) => {
  return beaconSessionFetch<AccountDeletion>(event, '/me/deletion', { method: 'GET' })
})
