export function useOAuth() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function oauthAuthorizationQuery(query: OAuthAuthorizationQuery) {
    return { key: oauthAuthorizationKey(query), query: () => requestFetch('/api/oauth/authorize', { query }) }
  }

  function authorizeOAuthClient(body: OAuthAuthorizeInput) {
    return requestFetch('/api/oauth/authorize', { method: 'POST', body, headers })
  }

  function oauthGrantsQuery() {
    return {
      key: oauthGrantsKey,
      query: ({ pageParam }: { pageParam: number }) => requestFetch('/api/me/oauth-grants', { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<OAuthGrant>) => page.next_cursor
    }
  }

  function revokeOAuthGrant(grantId: number) {
    return requestFetch(`/api/me/oauth-grants/${grantId}`, { method: 'DELETE', headers })
  }

  function mcpServerQuery() {
    return { key: mcpServerKey, query: () => requestFetch('/api/mcp-server') }
  }

  return { oauthAuthorizationQuery, authorizeOAuthClient, oauthGrantsQuery, revokeOAuthGrant, mcpServerQuery }
}
