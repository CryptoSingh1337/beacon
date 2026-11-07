export default defineEventHandler(async (event) => {
  const { projectKey, segmentId } = await getValidatedRouterParams(event, segmentParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/segments/${segmentId}`, { method: 'DELETE' })
})
