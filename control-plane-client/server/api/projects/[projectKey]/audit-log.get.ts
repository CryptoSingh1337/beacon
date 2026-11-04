export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const query = await getValidatedQuery(event, pageQuerySchema.parse)
  return beaconSessionFetch<Page<AuditEvent>>(event, `/projects/${projectKey}/audit-log`, { method: 'GET', query })
})
