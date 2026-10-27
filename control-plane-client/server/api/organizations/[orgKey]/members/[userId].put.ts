export default defineEventHandler(async (event) => {
  const { orgKey, userId } = await getValidatedRouterParams(event, organizationMemberParamsSchema.parse)
  const body = await readValidatedBody(event, organizationMemberRoleSchema.parse)
  return beaconSessionFetch<OrganizationMember>(event, `/organizations/${orgKey}/members/${userId}`, { method: 'PUT', body })
})
