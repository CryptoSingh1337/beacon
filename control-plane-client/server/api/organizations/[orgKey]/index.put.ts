export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  const body = await readValidatedBody(event, organizationSchema.parse)
  return beaconSessionFetch<Organization>(event, `/organizations/${orgKey}`, { method: 'PUT', body })
})
