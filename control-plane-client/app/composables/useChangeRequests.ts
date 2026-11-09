export function useChangeRequests() {
  const requestFetch = useRequestFetch()
  const queryCache = useQueryCache()
  const { notifyChangeRequest } = useNotify()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function changeRequestsQuery(projectKey: string, status: ChangeRequestStatus) {
    return {
      key: changeRequestListKey(projectKey, status),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/change-requests`, { query: { cursor: pageParam, status } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<ChangeRequest>) => page.next_cursor
    }
  }

  function pendingChangeRequestsQuery(projectKey: string, environmentId: number) {
    return {
      key: pendingChangeRequestsKey(projectKey, environmentId),
      query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/change-requests`, { query: { ...query, status: 'PENDING', environment_id: environmentId } }))
    }
  }

  function changeRequestQuery(projectKey: string, changeRequestId: number) {
    return {
      key: changeRequestKey(projectKey, changeRequestId),
      query: () => requestFetch(`/api/projects/${projectKey}/change-requests/${changeRequestId}`)
    }
  }

  function approveChangeRequest(projectKey: string, changeRequestId: number) {
    return requestFetch(`/api/projects/${projectKey}/change-requests/${changeRequestId}/approve`, { method: 'POST', headers })
  }

  function closeChangeRequest(projectKey: string, changeRequestId: number) {
    return requestFetch(`/api/projects/${projectKey}/change-requests/${changeRequestId}/close`, { method: 'POST', headers })
  }

  function changeRequestRaised(projectKey: string, request: ChangeRequest) {
    notifyChangeRequest(projectKey, request)
    return queryCache.invalidateQueries({ key: changeRequestsKey(projectKey) })
  }

  return { changeRequestsQuery, pendingChangeRequestsQuery, changeRequestQuery, approveChangeRequest, closeChangeRequest, changeRequestRaised }
}
