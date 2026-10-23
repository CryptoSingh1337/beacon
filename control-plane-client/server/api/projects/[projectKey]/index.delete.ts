export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}`, { method: 'DELETE' })
})
