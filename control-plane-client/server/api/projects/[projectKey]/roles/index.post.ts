export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, roleSchema.parse)
  return beaconSessionFetch<Role>(event, `/projects/${projectKey}/roles`, { body })
})
