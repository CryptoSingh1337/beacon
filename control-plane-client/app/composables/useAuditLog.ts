export function useAuditLog() {
  const requestFetch = useRequestFetch()

  function projectAuditLogQuery(projectKey: string) {
    return {
      key: projectAuditLogKey(projectKey),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/audit-log`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<AuditEvent>) => page.next_cursor
    }
  }

  function organizationAuditLogQuery(organizationKey: string) {
    return {
      key: organizationAuditLogKey(organizationKey),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/organizations/${organizationKey}/audit-log`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<AuditEvent>) => page.next_cursor
    }
  }

  return { projectAuditLogQuery, organizationAuditLogQuery }
}
