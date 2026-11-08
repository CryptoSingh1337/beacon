export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  const body = await readValidatedBody(event, memberPolicyRemoveSchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/policy`, { method: 'DELETE', body })
})
