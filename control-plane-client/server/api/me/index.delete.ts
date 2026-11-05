export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, accountDeletionSchema.parse)
  await beaconSessionFetch(event, '/me', { method: 'DELETE', body })
})
