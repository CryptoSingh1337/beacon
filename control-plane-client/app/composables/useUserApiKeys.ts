export function useUserApiKeys() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function userApiKeysQuery() {
    return {
      key: userApiKeysKey,
      query: ({ pageParam }: { pageParam: number }) => requestFetch('/api/me/api-keys', { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<UserApiKey>) => page.next_cursor
    }
  }

  function createUserApiKey(body: UserApiKeyInput) {
    return requestFetch('/api/me/api-keys', { method: 'POST', body, headers })
  }

  function revokeUserApiKey(apiKeyId: number) {
    return requestFetch(`/api/me/api-keys/${apiKeyId}`, { method: 'DELETE', headers })
  }

  return { userApiKeysQuery, createUserApiKey, revokeUserApiKey }
}
