export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, changePasswordSchema.parse)
  await changeBeaconPassword(event, body)
})
