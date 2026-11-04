export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, totpCodeSchema.parse)
  return beaconSessionFetch<RecoveryCodes>(event, '/me/totp/enable', { body })
})
