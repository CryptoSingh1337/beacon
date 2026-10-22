export default defineEventHandler(async (event) => {
  const { projectId, invitationId } = await getValidatedRouterParams(event, invitationParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectId}/invitations/${invitationId}`, { method: 'DELETE' })
})
