export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/policy`, { method: 'DELETE' })
})
