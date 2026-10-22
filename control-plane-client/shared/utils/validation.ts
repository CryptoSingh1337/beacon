import { z } from 'zod'

export const requiredString = (label: string) =>
  z.string({ error: `${label} is required` })
    .trim()
    .min(1, `${label} is required`)

export const email = requiredString('Email')
  .pipe(z.email('Enter a valid email address'))
