import { z } from 'zod'

const requiredString = (label: string) =>
  z.string({ error: `${label} is required` })
    .trim()
    .min(1, `${label} is required`)

const email = requiredString('Email')
  .pipe(z.email('Enter a valid email address'))

const password = requiredString('Password')
  .pipe(
    z.string()
      .min(8, 'Password must be at least 8 characters')
      .max(72, 'Password must be at most 72 characters')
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

export type SignIn = z.output<typeof signInSchema>
export type SignUp = z.output<typeof signUpSchema>
export type ForgotPassword = z.output<typeof forgotPasswordSchema>
export type ResetPassword = z.output<typeof resetPasswordSchema>
export type ChangePassword = z.output<typeof changePasswordSchema>
