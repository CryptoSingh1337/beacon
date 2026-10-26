export function useUserApiKeys() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function userApiKeysQuery() {
    return { key: userApiKeysKey, query: () => requestFetch('/api/me/api-keys') }
  }

  function createUserApiKey(body: UserApiKeyInput) {
    return requestFetch('/api/me/api-keys', { method: 'POST', body, headers })
  }

  function revokeUserApiKey(apiKeyId: number) {
    return requestFetch(`/api/me/api-keys/${apiKeyId}`, { method: 'DELETE', headers })
  }

  return { userApiKeysQuery, createUserApiKey, revokeUserApiKey }
}
