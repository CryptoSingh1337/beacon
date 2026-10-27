export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  const body = await readValidatedBody(event, organizationInvitationSchema.parse)
  return beaconSessionFetch<CreatedOrganizationInvitation>(event, `/organizations/${orgKey}/invitations`, { body })
})
