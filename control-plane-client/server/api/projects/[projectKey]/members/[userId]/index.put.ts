export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  const body = await readValidatedBody(event, memberRoleSchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}`, { method: 'PUT', body })
})
