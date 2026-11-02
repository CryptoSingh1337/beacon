export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, ruleCheckSchema.parse)
  return beaconSessionFetch<{ results: RuleCheck[] }>(event, `/projects/${projectKey}/attributes/check`, { body })
})
