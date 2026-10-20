export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, verifyEmailSchema.parse)
  await beaconFetch(event, '/verify-email', { body })
})
