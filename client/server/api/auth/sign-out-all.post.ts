export default defineEventHandler(async (event) => {
  await beaconSessionFetch(event, '/sign-out-all')
})
