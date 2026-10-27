export default defineEventHandler(async (event) => {
  const { orgKey, userId } = await getValidatedRouterParams(event, organizationMemberParamsSchema.parse)
  await beaconSessionFetch(event, `/organizations/${orgKey}/members/${userId}`, { method: 'DELETE' })
})
