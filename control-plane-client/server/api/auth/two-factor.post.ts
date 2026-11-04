export default defineEventHandler(async (event) => {
  const { code } = await readValidatedBody(event, totpCodeSchema.parse)
  await finishBeaconSignIn(event, code)
})
