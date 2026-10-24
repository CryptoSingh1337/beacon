export function useUserApiKeys() {
  const requestFetch = useRequestFetch()

  function userApiKeysQuery() {
    return { key: userApiKeysKey, query: () => requestFetch('/api/me/api-keys') }
  }

  function createUserApiKey(body: UserApiKeyInput) {
    return requestFetch('/api/me/api-keys', { method: 'POST', body })
  }

  function revokeUserApiKey(apiKeyId: number) {
    return requestFetch(`/api/me/api-keys/${apiKeyId}`, { method: 'DELETE' })
  }

  return { userApiKeysQuery, createUserApiKey, revokeUserApiKey }
}
