export default defineEventHandler(async (event) => {
  const credentials = await readValidatedBody(event, signInSchema.parse)
  await startBeaconSession(event, '/sign-in', credentials)
})
