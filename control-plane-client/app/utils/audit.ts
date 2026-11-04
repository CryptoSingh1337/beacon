interface AuditChange {
  template: string
  mono?: boolean
}

const auditChanges: Record<string, AuditChange> = {
  'project.created': { template: 'Created the project {target}' },
  'project.updated': { template: 'Edited the project {target}' },
  'project.deleted': { template: 'Deleted the project {target}' },
  'environment.created': { template: 'Created the environment {target}' },
  'environment.updated': { template: 'Edited the environment {target}' },
  'environment.deleted': { template: 'Deleted the environment {target}' },
  'member.joined': { template: 'Joined the project' },
  'member.roles_changed': { template: 'Changed {target}\'s roles' },
  'member.policy_changed': { template: 'Changed {target}\'s inline policy' },
  'member.removed': { template: 'Removed {target} from the project' },
  'member.left': { template: 'Left the project' },
  'invitation.created': { template: 'Invited {target}' },
  'invitation.revoked': { template: 'Revoked the invitation to {target}' },
  'role.created': { template: 'Created the role {target}' },
  'role.updated': { template: 'Edited the role {target}' },
  'role.deleted': { template: 'Deleted the role {target}' },
  'policy.created': { template: 'Created the policy {target}' },
  'policy.updated': { template: 'Edited the policy {target}' },
  'policy.deleted': { template: 'Deleted the policy {target}' },
  'api_key.created': { template: 'Created the API key {target}' },
  'api_key.revoked': { template: 'Revoked the API key {target}' },
  'attribute.created': { template: 'Created the attribute {target}', mono: true },
  'attribute.updated': { template: 'Edited the attribute {target}', mono: true },
  'attribute.deleted': { template: 'Deleted the attribute {target}', mono: true },
  'rollout_strategy.created': { template: 'Created the rollout strategy {target}' },
  'rollout_strategy.updated': { template: 'Edited the rollout strategy {target}' },
  'rollout_strategy.deleted': { template: 'Deleted the rollout strategy {target}' },
  'flag.created': { template: 'Created the flag {target}', mono: true },
  'flag.updated': { template: 'Edited the flag {target}', mono: true },
  'flag.restored': { template: 'Restored a version of {target}', mono: true },
  'flag.enabled': { template: 'Turned on {target}', mono: true },
  'flag.disabled': { template: 'Turned off {target}', mono: true },
  'flag.archived': { template: 'Archived {target}', mono: true },
  'flag.unarchived': { template: 'Unarchived {target}', mono: true },
  'flag.promoted': { template: 'Promoted {target}', mono: true },
  'flag.deleted': { template: 'Deleted the flag {target}', mono: true },
  'organization.created': { template: 'Created the organization {target}' },
  'organization.updated': { template: 'Renamed the organization to {target}' },
  'organization.deleted': { template: 'Deleted the organization {target}' },
  'organization_member.joined': { template: 'Joined the organization' },
  'organization_member.role_changed': { template: 'Changed {target}\'s role' },
  'organization_member.removed': { template: 'Removed {target} from the organization' },
  'organization_member.left': { template: 'Left the organization' },
  'organization_invitation.created': { template: 'Invited {target}' },
  'organization_invitation.revoked': { template: 'Revoked the invitation to {target}' }
}

export function auditChange(type: string) {
  const change = auditChanges[type]
  if (!change) {
    return undefined
  }
  const [before = '', after] = change.template.split('{target}')
  return { before, after, mono: change.mono ?? false }
}
