export function useMembers() {
  const requestFetch = useRequestFetch()

  function membersQuery(projectKey: string) {
    return { key: membersKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/members`) }
  }

  function permissionsQuery() {
    return { key: permissionsKey, query: () => requestFetch('/api/permissions') }
  }

  function updateMemberRole(projectKey: string, userId: number, body: MemberRoleInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}`, { method: 'PUT', body })
  }

  function removeMember(projectKey: string, userId: number) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}`, { method: 'DELETE' })
  }

  function addMemberPermissions(projectKey: string, userId: number, body: OverridesInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/permissions`, { method: 'POST', body })
  }

  function removeMemberPermissions(projectKey: string, userId: number, permissionIds: number[]) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/permissions`, { method: 'DELETE', query: { permission_ids: permissionIds } })
  }

  return { membersQuery, permissionsQuery, updateMemberRole, removeMember, addMemberPermissions, removeMemberPermissions }
}
