export default defineEventHandler(async (event) => {
  const credentials = await readValidatedBody(event, signInSchema.parse)
  await verifyTurnstile(event)
  await startBeaconSession(event, '/sign-in', credentials)
})
