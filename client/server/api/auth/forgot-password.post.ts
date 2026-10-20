export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, forgotPasswordSchema.parse)
  await beaconFetch(event, '/forgot-password', { body })
})
