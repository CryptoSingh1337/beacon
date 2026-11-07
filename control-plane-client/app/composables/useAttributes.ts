export function useAttributes() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function attributesQuery(projectKey: string) {
    return { key: attributesKey(projectKey), query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/attributes`, { query })) }
  }

  function attributeFlagsQuery(projectKey: string, attributeId: number) {
    return {
      key: attributeFlagsKey(projectKey, attributeId),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/attributes/${attributeId}/flags`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<FlagRef>) => page.next_cursor
    }
  }

  function attributeSegmentsQuery(projectKey: string, attributeId: number) {
    return {
      key: attributeSegmentsKey(projectKey, attributeId),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/attributes/${attributeId}/segments`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<Segment>) => page.next_cursor
    }
  }

  function ruleChecksQuery(projectKey: string, expressions: string[]) {
    return {
      key: ruleChecksKey(projectKey, expressions),
      query: async () => {
        const { results } = await requestFetch(`/api/projects/${projectKey}/attributes/check`, { method: 'POST', body: { expressions }, headers })
        return new Map(expressions.map((expression, index) => [expression, results[index]!]))
      },
      enabled: import.meta.client && expressions.length > 0
    }
  }

  function createAttribute(projectKey: string, body: AttributeInput) {
    return requestFetch(`/api/projects/${projectKey}/attributes`, { method: 'POST', body, headers })
  }

  function importAttributes(projectKey: string, body: AttributeImportInput) {
    return requestFetch(`/api/projects/${projectKey}/attributes/import`, { method: 'POST', body, headers })
  }

  function updateAttribute(projectKey: string, attributeId: number, body: AttributeUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/attributes/${attributeId}`, { method: 'PUT', body, headers })
  }

  function deleteAttribute(projectKey: string, attributeId: number) {
    return requestFetch(`/api/projects/${projectKey}/attributes/${attributeId}`, { method: 'DELETE', headers })
  }

  return { attributesQuery, attributeFlagsQuery, attributeSegmentsQuery, ruleChecksQuery, createAttribute, importAttributes, updateAttribute, deleteAttribute }
}
