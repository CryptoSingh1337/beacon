import type { FlagRollout, FlagRule, FlagType } from './projects'

export const changeRequestStatuses = ['PENDING', 'APPLIED', 'CLOSED'] as const

export type ChangeRequestStatus = typeof changeRequestStatuses[number]

export type ChangeRequestType = 'FLAG_CREATE' | 'FLAG_UPDATE' | 'FLAG_PATCH' | 'FLAG_RESTORE' | 'FLAG_ARCHIVE'
  | 'FLAG_UNARCHIVE' | 'FLAG_PROMOTE' | 'FLAG_DELETE' | 'SEGMENT_UPDATE'

export interface ChangeRequestFlag {
  id?: number
  key: string
  version: number
  target_version?: number
}

export interface ChangeRequestPatch {
  enabled?: boolean
  tags?: string[]
  temporary?: boolean
}

export interface ChangeRequestChange extends ChangeRequestPatch {
  schema: 'v1'
  flag_id?: number
  segment_id?: number
  version?: number
  restore_version?: number
  source_environment_id?: number
  flags?: ChangeRequestFlag[]
  key?: string
  name?: string
  description?: string
  type?: FlagType
  rules?: FlagRule[]
  rollout?: FlagRollout
  starts_at?: string
  ends_at?: string
  expression?: string
  before?: ChangeRequestPatch
}

export interface ChangeRequestActor {
  user_id: number
  name: string
  email: string
  image: string
}

export interface ChangeRequest {
  id: number
  project_id: number
  environment_id: number | null
  type: ChangeRequestType
  status: ChangeRequestStatus
  target_name: string
  change: ChangeRequestChange
  created_by: ChangeRequestActor
  updated_by: ChangeRequestActor | null
  created_at: string
  updated_at: string | null
}

export function isChangeRequest(value: unknown): value is ChangeRequest {
  return typeof value === 'object' && value !== null && 'target_name' in value
}
