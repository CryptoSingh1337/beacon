import { z } from 'zod'
import { projectSchema } from './projects'
import { email, requiredString } from './validation'

const password = requiredString('Password')
  .pipe(
    z.string()
      .refine(value => [...value].length >= 8, 'Password must be at least 8 characters')
      .refine(value => [...value].length <= 20, 'Password must be at most 20 characters')
      .refine(value => new TextEncoder().encode(value).length <= 72, 'Password must be at most 72 bytes')
  )

export const signInSchema = z.object({
  email,
  password: requiredString('Password')
})

export const signUpSchema = z.object({
  name: requiredString('Name'),
  email,
  password
})

export const verifyEmailSchema = z.object({
  token: requiredString('Token')
})

export const forgotPasswordSchema = z.object({
  email
})

export const resetPasswordSchema = z.object({
  token: requiredString('Token'),
  password
})

export const changePasswordSchema = z.object({
  current_password: requiredString('Current password'),
  new_password: password
})

export const profileSchema = z.object({
  name: projectSchema.shape.name,
  image: z.string()
    .trim()
    .refine(value => [...value].length <= 2048, 'Picture URL must be at most 2048 characters')
    .refine(value => !value || URL.parse(value)?.protocol === 'https:', 'Enter an https URL')
})

export const accountDeletionSchema = z.object({
  code: z.string().optional()
})

export interface SoleOwnedOrganization {
  id: number
  key: string
  name: string
  member_count: number
  project_count: number
}

export interface AccountDeletion {
  organizations: SoleOwnedOrganization[]
}

export type SignIn = z.output<typeof signInSchema>
export type SignUp = z.output<typeof signUpSchema>
export type ForgotPassword = z.output<typeof forgotPasswordSchema>
export type ResetPassword = z.output<typeof resetPasswordSchema>
export type ChangePassword = z.output<typeof changePasswordSchema>
export type Profile = z.output<typeof profileSchema>
export type AccountDeletionInput = z.output<typeof accountDeletionSchema>
