export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, environmentProtectionSchema.parse)
  return beaconSessionFetch<Environment>(event, `/projects/${projectKey}/environment-protection`, { method: 'PUT', body })
})
