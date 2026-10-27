export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, acceptInvitationSchema.parse)
  return beaconSessionFetch<Organization>(event, '/accept-organization-invitation', { body })
})
