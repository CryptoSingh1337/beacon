export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, resetPasswordSchema.parse)
  await beaconFetch('/reset-password', { body })
})
