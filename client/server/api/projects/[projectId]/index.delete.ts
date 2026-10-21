export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectId}`, { method: 'DELETE' })
})
