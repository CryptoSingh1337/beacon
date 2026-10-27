export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, signUpSchema.parse)
  await verifyTurnstile(event)
  await beaconFetch(event, '/sign-up', { body })
  setResponseStatus(event, 201)
})
