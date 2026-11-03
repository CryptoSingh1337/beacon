export function useFlags() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function flagsQuery(projectKey: string, environmentId: number, filter: FlagFilter) {
    return {
      key: flagListKey(projectKey, environmentId, filter),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags`, {
        query: { cursor: pageParam, q: filter.q, tag: filter.tags, archived: filter.archived ? 'true' : undefined }
      }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<Flag>) => page.next_cursor
    }
  }

  function flagTagsQuery(projectKey: string, environmentId: number) {
    return {
      key: flagTagsKey(projectKey, environmentId),
      query: () => requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flag-tags`)
    }
  }

  function flagQuery(projectKey: string, environmentId: number, flagId: number) {
    return {
      key: flagKey(projectKey, environmentId, flagId),
      query: () => requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`)
    }
  }

  function createFlag(projectKey: string, environmentId: number, body: FlagInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags`, { method: 'POST', body, headers })
  }

  function updateFlag(projectKey: string, environmentId: number, flagId: number, body: FlagUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'PUT', body, headers })
  }

  function patchFlag(projectKey: string, environmentId: number, flagId: number, body: FlagPatchInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'PATCH', body, headers })
  }

  function archiveFlags(projectKey: string, environmentId: number, body: FlagIdsInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/archive`, { method: 'POST', body, headers })
  }

  function unarchiveFlags(projectKey: string, environmentId: number, body: FlagIdsInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/unarchive`, { method: 'POST', body, headers })
  }

  function flagComparisonQuery(projectKey: string, environmentId: number, sourceEnvironmentId: number, differs: boolean) {
    return {
      key: flagComparisonKey(projectKey, environmentId, sourceEnvironmentId, differs),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/compare`, {
        query: { cursor: pageParam, source_environment_id: sourceEnvironmentId, differs: differs ? 'true' : 'false' }
      }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<FlagPair>) => page.next_cursor
    }
  }

  function promoteFlags(projectKey: string, environmentId: number, body: FlagPromoteInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/promote`, { method: 'POST', body, headers })
  }

  function deleteFlag(projectKey: string, environmentId: number, flagId: number) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'DELETE', headers })
  }

  function testFlag(projectKey: string, environmentId: number, flagId: number, body: FlagTestInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/test`, { method: 'POST', body, headers })
  }

  function flagVersionsQuery(projectKey: string, environmentId: number, flagId: number) {
    return {
      key: flagVersionsKey(projectKey, environmentId, flagId),
      query: ({ pageParam }: { pageParam: number }) => requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/versions`, { query: { cursor: pageParam } }),
      initialPageParam: 0,
      getNextPageParam: (page: Page<FlagVersion>) => page.next_cursor
    }
  }

  function flagVersionQuery(projectKey: string, environmentId: number, flagId: number, version: number) {
    return {
      key: flagVersionKey(projectKey, environmentId, flagId, version),
      staleTime: Number.POSITIVE_INFINITY,
      query: async () => {
        const page = await requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/versions`, { query: { cursor: version + 1, limit: 2 } })
        const [found, previous] = page.items
        if (found?.version !== version) {
          throw createError({ status: 404, statusText: `Version ${version} not found` })
        }
        return { version: found, previous: previous ?? null }
      }
    }
  }

  function restoreFlagVersion(projectKey: string, environmentId: number, flagId: number, version: number, body: FlagRestoreInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}/versions/${version}/restore`, { method: 'POST', body, headers })
  }

  return {
    flagsQuery,
    flagTagsQuery,
    flagQuery,
    createFlag,
    updateFlag,
    patchFlag,
    archiveFlags,
    unarchiveFlags,
    flagComparisonQuery,
    promoteFlags,
    deleteFlag,
    testFlag,
    flagVersionsQuery,
    flagVersionQuery,
    restoreFlagVersion
  }
}
