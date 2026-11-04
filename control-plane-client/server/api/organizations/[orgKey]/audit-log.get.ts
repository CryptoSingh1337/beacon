export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<AuditEvent>>(event, `/organizations/${orgKey}/audit-log`, { method: 'GET', query })
})
