export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  return beaconSessionFetch<OrganizationInvitation[]>(event, `/organizations/${orgKey}/invitations`, { method: 'GET' })
})
