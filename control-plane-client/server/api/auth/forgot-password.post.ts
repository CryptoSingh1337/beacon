export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, forgotPasswordSchema.parse)
  await verifyTurnstile(event)
  await beaconFetch(event, '/forgot-password', { body })
})
