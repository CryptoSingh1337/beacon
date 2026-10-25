export default defineEventHandler(async (event) => {
  const { projectKey, roleId } = await getValidatedRouterParams(event, roleParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/roles/${roleId}`, { method: 'DELETE' })
})
