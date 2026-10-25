export function useMembers() {
  const requestFetch = useRequestFetch()

  function membersQuery(projectKey: string) {
    return { key: membersKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/members`) }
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

  function setMemberEnvironmentRole(projectKey: string, userId: number, environmentId: number, body: EnvironmentRoleInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/environments/${environmentId}`, { method: 'PUT', body })
  }

  function removeMemberEnvironmentRole(projectKey: string, userId: number, environmentId: number) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/environments/${environmentId}`, { method: 'DELETE' })
  }

  function addMemberEnvironmentPermissions(projectKey: string, userId: number, environmentId: number, body: OverridesInput) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/environments/${environmentId}/permissions`, { method: 'POST', body })
  }

  function removeMemberEnvironmentPermissions(projectKey: string, userId: number, environmentId: number, permissionIds: number[]) {
    return requestFetch(`/api/projects/${projectKey}/members/${userId}/environments/${environmentId}/permissions`, { method: 'DELETE', query: { permission_ids: permissionIds } })
  }

  return {
    membersQuery,
    updateMemberRole,
    removeMember,
    addMemberPermissions,
    removeMemberPermissions,
    setMemberEnvironmentRole,
    removeMemberEnvironmentRole,
    addMemberEnvironmentPermissions,
    removeMemberEnvironmentPermissions
  }
}
