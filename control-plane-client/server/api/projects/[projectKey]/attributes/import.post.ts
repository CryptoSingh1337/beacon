export default defineEventHandler(async (event) => {
  const { projectKey } = await getValidatedRouterParams(event, projectParamsSchema.parse)
  const body = await readValidatedBody(event, attributeImportSchema.parse)
  return beaconSessionFetch<AttributeImport>(event, `/projects/${projectKey}/attributes/import`, { body })
})
