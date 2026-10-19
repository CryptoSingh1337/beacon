import { z } from 'zod'

const email = z.email('Enter a valid email')
const password = z.string()
  .min(8, 'Password must be at least 8 characters')
  .max(72, 'Password must be at most 72 characters')

export const signInSchema = z.object({
  email,
  password: z.string().min(1, 'Enter your password')
})

export const signUpSchema = z.object({
  name: z.string().trim().min(1, 'Enter your name'),
  email,
  password
})

export type SignIn = z.output<typeof signInSchema>
export type SignUp = z.output<typeof signUpSchema>
