export const projectsKey = ['projects']

export const projectAccessKey = ['projects', 'access']

export function environmentsKey(projectKey: string) {
  return ['environments', projectKey]
}

export function invitationsKey(projectKey: string) {
  return ['invitations', projectKey]
}
