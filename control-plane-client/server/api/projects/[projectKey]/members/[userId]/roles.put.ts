export default defineEventHandler(async (event) => {
  const { projectKey, userId } = await getValidatedRouterParams(event, memberParamsSchema.parse)
  const body = await readValidatedBody(event, memberRolesUpdateSchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/roles`, { method: 'PUT', body })
})
