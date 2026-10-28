export default defineEventHandler(async (event) => {
  const { projectKey, roleId } = await getValidatedRouterParams(event, roleParamsSchema.parse)
  const body = await readValidatedBody(event, roleUpdateSchema.parse)
  return beaconSessionFetch<Role>(event, `/projects/${projectKey}/roles/${roleId}`, { method: 'PUT', body })
})
