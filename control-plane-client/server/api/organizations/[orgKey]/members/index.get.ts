export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  return beaconSessionFetch<OrganizationMember[]>(event, `/organizations/${orgKey}/members`, { method: 'GET' })
})
