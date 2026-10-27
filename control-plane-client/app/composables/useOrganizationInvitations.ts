export function useOrganizationInvitations() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function organizationInvitationsQuery(organizationKey: string) {
    return {
      key: organizationInvitationsKey(organizationKey),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/organizations/${organizationKey}/invitations`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<OrganizationInvitation>) => page.next_cursor
    }
  }

  function createOrganizationInvitation(organizationKey: string, body: OrganizationInvitationInput) {
    return requestFetch(`/api/organizations/${organizationKey}/invitations`, { method: 'POST', body, headers })
  }

  function revokeOrganizationInvitation(organizationKey: string, invitationId: number) {
    return requestFetch(`/api/organizations/${organizationKey}/invitations/${invitationId}`, { method: 'DELETE', headers })
  }

  function acceptOrganizationInvitation(token: string) {
    return requestFetch('/api/accept-organization-invitation', { method: 'POST', body: { token }, headers })
  }

  return { organizationInvitationsQuery, createOrganizationInvitation, revokeOrganizationInvitation, acceptOrganizationInvitation }
}
