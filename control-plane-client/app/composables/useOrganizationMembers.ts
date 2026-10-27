export function useOrganizationMembers() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function organizationMembersQuery(organizationKey: string) {
    return {
      key: organizationMembersKey(organizationKey),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/organizations/${organizationKey}/members`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<OrganizationMember>) => page.next_cursor
    }
  }

  function setOrganizationMemberRole(organizationKey: string, userId: number, body: OrganizationMemberRoleInput) {
    return requestFetch(`/api/organizations/${organizationKey}/members/${userId}`, { method: 'PUT', body, headers })
  }

  function removeOrganizationMember(organizationKey: string, userId: number) {
    return requestFetch(`/api/organizations/${organizationKey}/members/${userId}`, { method: 'DELETE', headers })
  }

  function leaveOrganization(organizationKey: string) {
    return requestFetch(`/api/organizations/${organizationKey}/members/me`, { method: 'DELETE', headers })
  }

  return { organizationMembersQuery, setOrganizationMemberRole, removeOrganizationMember, leaveOrganization }
}
