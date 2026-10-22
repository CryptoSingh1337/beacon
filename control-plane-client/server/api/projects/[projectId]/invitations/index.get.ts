export default defineEventHandler(async (event) => {
  const { projectId } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  return beaconSessionFetch<Invitation[]>(event, `/projects/${projectId}/invitations`, { method: 'GET' })
})
