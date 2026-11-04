export interface AuditEvent {
  id: number
  type: string
  actor: {
    user_id: number
    name: string
    email: string
    image: string
  }
  target: {
    id: number
    name: string
  }
  environment: {
    id: number
    key: string
    name: string
  } | null
  created_at: string
}
