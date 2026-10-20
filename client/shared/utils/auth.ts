import { z } from 'zod'

const requiredString = (label: string) =>
  z.string({ error: `${label} is required` })
    .trim()
    .min(1, `${label} is required`)

const email = requiredString('Email')
  .pipe(z.email('Enter a valid email address'))

export const signInSchema = z.object({
  email,
  password: requiredString('Password')
})

export const signUpSchema = z.object({
  name: requiredString('Name'),
  email,
  password: requiredString('Password')
    .pipe(
      z.string()
        .min(8, 'Password must be at least 8 characters')
        .max(72, 'Password must be at most 72 characters')
    )
})

export const verifyEmailSchema = z.object({
  token: requiredString('Token')
})

export type SignIn = z.output<typeof signInSchema>
export type SignUp = z.output<typeof signUpSchema>
