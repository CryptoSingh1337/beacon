export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  await beaconSessionFetch(event, `/organizations/${orgKey}/members/me`, { method: 'DELETE' })
})
