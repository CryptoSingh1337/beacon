export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, invitationSchema.parse)
  return beaconSessionFetch<CreatedInvitation>(event, `/projects/${projectKey}/invitations`, { body })
})
