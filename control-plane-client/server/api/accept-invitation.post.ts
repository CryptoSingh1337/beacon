export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, acceptInvitationSchema.parse)
  return beaconSessionFetch<Project>(event, '/accept-invitation', { body })
})
