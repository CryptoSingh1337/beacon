export function useInvitations() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function invitationsQuery(projectKey: string) {
    return {
      key: invitationsKey(projectKey),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/invitations`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<Invitation>) => page.next_cursor
    }
  }

  function invitationRolesQuery(projectKey: string) {
    return { key: invitationRolesKey(projectKey), query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/invitations/roles`, { query })) }
  }

  function createInvitation(projectKey: string, body: InvitationInput) {
    return requestFetch(`/api/projects/${projectKey}/invitations`, { method: 'POST', body, headers })
  }

  function revokeInvitation(projectKey: string, invitationId: number) {
    return requestFetch(`/api/projects/${projectKey}/invitations/${invitationId}`, { method: 'DELETE', headers })
  }

  function acceptInvitation(token: string) {
    return requestFetch('/api/accept-invitation', { method: 'POST', body: { token }, headers })
  }

  return { invitationsQuery, invitationRolesQuery, createInvitation, revokeInvitation, acceptInvitation }
}
