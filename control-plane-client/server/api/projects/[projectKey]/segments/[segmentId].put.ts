export default defineEventHandler(async (event) => {
  const { projectKey, segmentId } = await getValidatedRouterParams(event, segmentParamsSchema.parse)
  const body = await readValidatedBody(event, segmentUpdateSchema.parse)
  return beaconSessionFetch<Segment | ChangeRequest>(event, `/projects/${projectKey}/segments/${segmentId}`, { method: 'PUT', body })
})
