export function useSegments() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function segmentsQuery(projectKey: string) {
    return {
      key: segmentsKey(projectKey),
      query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/segments`, { query }))
    }
  }

  function segmentFlagsQuery(projectKey: string, segmentId: number) {
    return {
      key: segmentFlagsKey(projectKey, segmentId),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/segments/${segmentId}/flags`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<FlagRef>) => page.next_cursor
    }
  }

  function createSegment(projectKey: string, body: SegmentInput) {
    return requestFetch(`/api/projects/${projectKey}/segments`, { method: 'POST', body, headers })
  }

  function updateSegment(projectKey: string, segmentId: number, body: SegmentUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/segments/${segmentId}`, { method: 'PUT', body, headers })
  }

  function deleteSegment(projectKey: string, segmentId: number) {
    return requestFetch(`/api/projects/${projectKey}/segments/${segmentId}`, { method: 'DELETE', headers })
  }

  return { segmentsQuery, segmentFlagsQuery, createSegment, updateSegment, deleteSegment }
}
