export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/members/${userId}`, { method: 'DELETE' })
})
