export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, organizationSchema.parse)
  return beaconSessionFetch<Organization>(event, '/organizations', { body })
})
