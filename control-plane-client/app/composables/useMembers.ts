export function useMembers() {
  const requestFetch = useRequestFetch()

  function membersQuery(projectKey: string) {
    return { key: membersKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/members`) }
  }

  function setMemberRoles(projectKey: string, userId: number, body: MemberRolesInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/roles`, { method: 'PUT', body })
  }

  function setMemberPolicy(projectKey: string, userId: number, body: MemberPolicyInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/policy`, { method: 'PUT', body })
  }

  function removeMemberPolicy(projectKey: string, userId: number) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/policy`, { method: 'DELETE' })
  }

  function removeMember(projectKey: string, userId: number) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}`, { method: 'DELETE' })
  }

  function leaveProject(projectKey: string) {
    return requestFetch(`/api/projects/${projectKey}/members/me`, { method: 'DELETE' })
  }

  return { membersQuery, setMemberRoles, setMemberPolicy, removeMemberPolicy, removeMember, leaveProject }
}
