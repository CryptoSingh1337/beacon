export default defineEventHandler(async (event) => {
  const credentials = await readValidatedBody(event, signInSchema.parse)
  await verifyTurnstile(event)
  const { twoFactor } = await startBeaconSession(event, '/sign-in', credentials)
  return { two_factor: twoFactor }
})
