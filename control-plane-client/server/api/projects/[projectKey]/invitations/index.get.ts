export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Invitation[]>(event, `/projects/${projectKey}/invitations`, { method: 'GET' })
})
