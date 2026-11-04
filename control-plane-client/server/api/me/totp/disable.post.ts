export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, totpCodeSchema.parse)
  await beaconSessionFetch(event, '/me/totp/disable', { body })
})
