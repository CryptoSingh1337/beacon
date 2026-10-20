
import { z } from 'zod'

// Normalize optional form inputs before validation.
const normalizeStringInput = (value: unknown): unknown =>
  value == null ? '' : value

const normalizeNumberInput = (value: unknown): unknown =>
  value === '' || value == null ? undefined : value

export const requiredTrimmedString = (fieldLabel: string) =>
  z.preprocess(
    normalizeStringInput,
    z.string({ error: `${fieldLabel} is required` })
      .trim()
      .min(1, `${fieldLabel} is required`)
  )

export const requiredEmailString = () =>
  requiredTrimmedString('Email')
    .pipe(z.email('Enter a valid email address'))

export const requiredPasswordString = (fieldLabel: string) =>
  requiredTrimmedString(fieldLabel)
    .pipe(
      z.string()
        .min(8, `${fieldLabel} must be at least 8 characters`)
        .max(72, `${fieldLabel} must be at most 72 characters`)
    )

const email = requiredEmailString()

const password = requiredPasswordString('Password')

export const signInSchema = z.object({
  email,
  password: requiredTrimmedString('Password')
    .pipe(z.string().min(1, 'Enter your password'))
})

export const signUpSchema = z.object({
  name: requiredTrimmedString('Name'),
  email,
  password
})

export type SignIn = z.output<typeof signInSchema>
export type SignUp = z.output<typeof signUpSchema>
