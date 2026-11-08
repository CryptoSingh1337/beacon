export function useMembers() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function membersQuery(projectKey: string) {
    return {
      key: membersKey(projectKey),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/members`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<Member>) => page.next_cursor
    }
  }

  function setMemberRoles(projectKey: string, userId: number, body: MemberRolesUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/roles`, { method: 'PUT', body, headers })
  }

  function setMemberPolicy(projectKey: string, userId: number, body: MemberPolicyUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/policy`, { method: 'PUT', body, headers })
  }

  function removeMemberPolicy(projectKey: string, userId: number, body: MemberPolicyRemoveInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/policy`, { method: 'DELETE', body, headers })
  }

  function removeMember(projectKey: string, userId: number) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}`, { method: 'DELETE', headers })
  }

  function leaveProject(projectKey: string) {
    return requestFetch(`/api/projects/${projectKey}/members/me`, { method: 'DELETE', headers })
  }

  return { membersQuery, setMemberRoles, setMemberPolicy, removeMemberPolicy, removeMember, leaveProject }
}
