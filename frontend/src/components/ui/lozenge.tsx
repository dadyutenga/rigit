import type { HTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

const tones = {
  default: 'lozenge',
  success: 'lozenge lozenge-success',
  warning: 'lozenge lozenge-warning',
  danger: 'lozenge lozenge-danger',
  information: 'lozenge lozenge-information',
} as const

export function Lozenge({
  tone = 'default',
  className,
  ...props
}: HTMLAttributes<HTMLSpanElement> & { tone?: keyof typeof tones }) {
  return <span className={cn(tones[tone], className)} {...props} />
}

export function statusTone(value: string): keyof typeof tones {
  if (value === 'done' || value === 'completed' || value === 'finished' || value === 'active') return 'success'
  if (value === 'in_progress' || value === 'reading' || value === 'high') return 'information'
  if (value === 'urgent') return 'danger'
  if (value === 'medium' || value === 'queued') return 'warning'
  return 'default'
}

export function formatStatus(value: string) {
  const text = value.replaceAll('_', ' ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}
