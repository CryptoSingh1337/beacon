export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, totpSetupSchema.parse)
  return beaconSessionFetch<TotpSetup>(event, '/me/totp/setup', { body })
})
