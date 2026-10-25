export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  const body = await readValidatedBody(event, memberPolicySchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/policy`, { method: 'PUT', body })
})
