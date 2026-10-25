export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, policySchema.parse)
  return beaconSessionFetch<Policy>(event, `/projects/${projectKey}/policies`, { body })
})
