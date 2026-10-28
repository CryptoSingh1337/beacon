export function useRoles() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function rolesQuery(projectKey: string) {
    return { key: rolesKey(projectKey), query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/roles`, { query })) }
  }

  function createRole(projectKey: string, body: RoleInput) {
    return requestFetch(`/api/projects/${projectKey}/roles`, { method: 'POST', body, headers })
  }

  function updateRole(projectKey: string, roleId: number, body: RoleUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/roles/${roleId}`, { method: 'PUT', body, headers })
  }

  function deleteRole(projectKey: string, roleId: number) {
    return requestFetch(`/api/projects/${projectKey}/roles/${roleId}`, { method: 'DELETE', headers })
  }

  return { rolesQuery, createRole, updateRole, deleteRole }
}
