export default defineEventHandler(async (event) => {
  const { name, email, password } = await readValidatedBody(event, signUpSchema.parse)
  await beaconFetch('/sign-up', { body: { name, email, password } })
  await startBeaconSession(event, '/sign-in', { email, password })
  setResponseStatus(event, 201)
})
