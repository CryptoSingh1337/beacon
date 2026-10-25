export default defineEventHandler(async (event) => {
  const { projectKey, userId, environmentId } = await getValidatedRouterParams(event, memberEnvironmentParamsSchema.parse)
  const body = await readValidatedBody(event, overridesSchema.parse)
  return beaconSessionFetch<Member>(event, `/projects/${projectKey}/members/${userId}/environments/${environmentId}/permissions`, { body })
})
