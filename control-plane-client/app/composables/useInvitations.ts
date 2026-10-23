export function useInvitations() {
  const requestFetch = useRequestFetch()

  function invitationsQuery(projectId: number) {
    return { key: invitationsKey(projectId), query: () => requestFetch(`/api/projects/${projectId}/invitations`) }
  }

  function createInvitation(projectId: number, body: InvitationInput) {
    return requestFetch(`/api/projects/${projectId}/invitations`, { method: 'POST', body })
  }

  function revokeInvitation(projectId: number, invitationId: number) {
    return requestFetch(`/api/projects/${projectId}/invitations/${invitationId}`, { method: 'DELETE' })
  }

  function acceptInvitation(token: string) {
    return requestFetch('/api/accept-invitation', { method: 'POST', body: { token } })
  }

  return { invitationsQuery, createInvitation, revokeInvitation, acceptInvitation }
}
