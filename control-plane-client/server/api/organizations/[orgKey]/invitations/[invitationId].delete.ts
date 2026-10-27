export default defineEventHandler(async (event) => {
  const { orgKey, invitationId } = await getValidatedRouterParams(event, organizationInvitationParamsSchema.parse)
  await beaconSessionFetch(event, `/organizations/${orgKey}/invitations/${invitationId}`, { method: 'DELETE' })
})
