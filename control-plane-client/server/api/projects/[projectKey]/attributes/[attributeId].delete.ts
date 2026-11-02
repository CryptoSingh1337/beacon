export default defineEventHandler(async (event) => {
  const { projectKey, attributeId } = await getValidatedRouterParams(event, attributeParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/attributes/${attributeId}`, { method: 'DELETE' })
})
