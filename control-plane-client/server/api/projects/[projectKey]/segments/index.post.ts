export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, segmentSchema.parse)
  return beaconSessionFetch<Segment>(event, `/projects/${projectKey}/segments`, { body })
})
