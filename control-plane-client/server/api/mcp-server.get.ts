export default defineEventHandler(async () => {
  const { beacon } = useRuntimeConfig()
  try {
    const metadata = await $fetch<{ resource: string }>('/.well-known/oauth-protected-resource/mcp', { baseURL: beacon.apiUrl })
    return { url: metadata.resource }
  } catch {
    throw createError({ statusCode: 502, message: 'Couldn\'t read Beacon\'s MCP server URL' })
  }
})
