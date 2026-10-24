export function usePermissions() {
  const requestFetch = useRequestFetch()

  function permissionsQuery() {
    return { key: permissionsKey, query: () => requestFetch('/api/permissions') }
  }

  return { permissionsQuery }
}
