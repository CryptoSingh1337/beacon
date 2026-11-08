export interface AuditEvent {
  id: number
  type: string
  actor: {
    user_id: number
    name: string
    email: string
    image: string
  }
  api_key: {
    id: number
    name: string
  } | null
  mcp: {
    id: number
    name: string
  } | null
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
