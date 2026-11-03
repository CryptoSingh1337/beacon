export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, profileSchema.parse)
  await beaconSessionFetch(event, '/me', { method: 'PUT', body })
})
