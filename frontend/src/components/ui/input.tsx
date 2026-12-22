import type { InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      className={cn(
        'h-9 w-full rounded-md border border-[color:var(--color-input-border)] bg-card px-3 text-sm text-foreground outline-none placeholder:text-[color:var(--color-subtlest)] focus:border-accent focus:shadow-[0_0_0_3px_color-mix(in_srgb,var(--color-accent)_20%,transparent)]',
        className,
      )}
      {...props}
    />
  )
}
