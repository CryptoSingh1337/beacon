import { z } from 'zod'
import { requiredString } from './validation'

export const totpCodeSchema = z.object({
  code: requiredString('Code')
})

export const totpPasswordSchema = z.object({
  password: requiredString('Password')
})

export const totpSetupSchema = z.object({
  password: z.string().optional()
})

export type TotpCode = z.output<typeof totpCodeSchema>
export type TotpPassword = z.output<typeof totpPasswordSchema>
export type TotpSetupInput = z.output<typeof totpSetupSchema>

export interface TotpStatus {
  enabled: boolean
  recovery_codes_left: number
}

export interface TotpSetup {
  secret: string
  uri: string
  qr_code: string
}

export interface RecoveryCodes {
  recovery_codes: string[]
}
