export const projectsKey = ['projects']

export const projectAccessKey = ['projects', 'access']

export function environmentsKey(projectId: number) {
  return ['environments', projectId]
}

export function invitationsKey(projectId: number) {
  return ['invitations', projectId]
}
