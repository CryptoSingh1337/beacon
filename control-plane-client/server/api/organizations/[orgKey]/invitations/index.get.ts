export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<OrganizationInvitation>>(event, `/organizations/${orgKey}/invitations`, { method: 'GET', query })
})
