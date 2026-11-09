export default defineEventHandler(async (event) => {
  const { projectKey, environmentId } = await getValidatedRouterParams(event, environmentParamsSchema.parse)
  const body = await readValidatedBody(event, flagIdsSchema.parse)
  return beaconSessionFetch<ChangeRequest | undefined>(event, `/projects/${projectKey}/environments/${environmentId}/flags/unarchive`, { method: 'POST', body })
})
