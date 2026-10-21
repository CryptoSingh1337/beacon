export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, projectSchema.parse)
  return beaconSessionFetch<Project>(event, '/projects', { body })
})
