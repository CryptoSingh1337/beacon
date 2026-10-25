export function useRoles() {
  const requestFetch = useRequestFetch()

  function rolesQuery(projectKey: string) {
    return { key: rolesKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/roles`) }
  }

  function createRole(projectKey: string, body: RoleInput) {
    return requestFetch(`/api/projects/${projectKey}/roles`, { method: 'POST', body })
  }

  function updateRole(projectKey: string, roleId: number, body: RoleInput) {
    return requestFetch(`/api/projects/${projectKey}/roles/${roleId}`, { method: 'PUT', body })
  }

  function deleteRole(projectKey: string, roleId: number) {
    return requestFetch(`/api/projects/${projectKey}/roles/${roleId}`, { method: 'DELETE' })
  }

  return { rolesQuery, createRole, updateRole, deleteRole }
}
