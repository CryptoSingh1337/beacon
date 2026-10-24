export const projectsKey = ['projects']

export const projectAccessKey = ['projects', 'access']

export function environmentsKey(projectKey: string) {
  return ['environments', projectKey]
}

export function invitationsKey(projectKey: string) {
  return ['invitations', projectKey]
}

export function membersKey(projectKey: string) {
  return ['members', projectKey]
}

export function apiKeysKey(projectKey: string) {
  return ['api-keys', projectKey]
}

export const permissionsKey = ['permissions']

export const userApiKeysKey = ['user-api-keys']
