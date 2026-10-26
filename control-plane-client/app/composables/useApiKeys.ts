export function useApiKeys() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function apiKeysQuery(projectKey: string) {
    return { key: apiKeysKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/api-keys`) }
  }

  function createApiKey(projectKey: string, body: ApiKeyInput) {
    return requestFetch(`/api/projects/${projectKey}/api-keys`, { method: 'POST', body, headers })
  }

  function revokeApiKey(projectKey: string, apiKeyId: number) {
    return requestFetch(`/api/projects/${projectKey}/api-keys/${apiKeyId}`, { method: 'DELETE', headers })
  }

  return { apiKeysQuery, createApiKey, revokeApiKey }
}
