export default defineEventHandler(async (event) => {
  const { orgKey } = await getValidatedRouterParams(event, organizationParamsSchema.parse)
  const body = await readValidatedBody(event, projectSchema.parse)
  return beaconSessionFetch<Project>(event, `/organizations/${orgKey}/projects`, { body })
})
