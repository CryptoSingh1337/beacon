export default defineEventHandler(async (event) => {
  const { projectKey, invitationId } = await getValidatedRouterParams(event, invitationParamsSchema.parse)
  await beaconSessionFetch(event, `/projects/${projectKey}/invitations/${invitationId}`, { method: 'DELETE' })
})
