const auditTemplates: Record<string, string> = {
  'project.created': 'Created the project {target}',
  'project.updated': 'Edited the project {target}',
  'project.deleted': 'Deleted the project {target}',
  'environment.created': 'Created the environment {target}',
  'environment.updated': 'Edited the environment {target}',
  'environment.deleted': 'Deleted the environment {target}',
  'member.joined': 'Joined the project',
  'member.roles_changed': 'Changed {target}\'s roles',
  'member.policy_changed': 'Changed {target}\'s inline policy',
  'member.removed': 'Removed {target} from the project',
  'member.left': 'Left the project',
  'invitation.created': 'Invited {target}',
  'invitation.revoked': 'Revoked the invitation to {target}',
  'role.created': 'Created the role {target}',
  'role.updated': 'Edited the role {target}',
  'role.deleted': 'Deleted the role {target}',
  'policy.created': 'Created the policy {target}',
  'policy.updated': 'Edited the policy {target}',
  'policy.deleted': 'Deleted the policy {target}',
  'api_key.created': 'Created the API key {target}',
  'api_key.revoked': 'Revoked the API key {target}',
  'attribute.created': 'Created the attribute {target}',
  'attribute.updated': 'Edited the attribute {target}',
  'attribute.deleted': 'Deleted the attribute {target}',
  'rollout_strategy.created': 'Created the rollout strategy {target}',
  'rollout_strategy.updated': 'Edited the rollout strategy {target}',
  'rollout_strategy.deleted': 'Deleted the rollout strategy {target}',
  'segment.created': 'Created the segment {target}',
  'segment.updated': 'Edited the segment {target}',
  'segment.deleted': 'Deleted the segment {target}',
  'flag.created': 'Created the flag {target}',
  'flag.updated': 'Edited the flag {target}',
  'flag.restored': 'Restored a version of {target}',
  'flag.enabled': 'Turned on {target}',
  'flag.disabled': 'Turned off {target}',
  'flag.archived': 'Archived {target}',
  'flag.unarchived': 'Unarchived {target}',
  'flag.promoted': 'Promoted {target}',
  'flag.deleted': 'Deleted the flag {target}',
  'organization.created': 'Created the organization {target}',
  'organization.updated': 'Renamed the organization to {target}',
  'organization.deleted': 'Deleted the organization {target}',
  'organization_member.joined': 'Joined the organization',
  'organization_member.role_changed': 'Changed {target}\'s role',
  'organization_member.removed': 'Removed {target} from the organization',
  'organization_member.left': 'Left the organization',
  'organization_invitation.created': 'Invited {target}',
  'organization_invitation.revoked': 'Revoked the invitation to {target}'
}

export function auditChange(type: string) {
  const template = auditTemplates[type]
  if (!template) {
    return undefined
  }
  const [before = '', after] = template.split('{target}')
  return { before, after, mono: type.startsWith('flag.') || type.startsWith('attribute.') || type.startsWith('segment.') }
}
