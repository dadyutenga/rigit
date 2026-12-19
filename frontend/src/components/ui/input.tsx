import type { InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      className={cn(
        'h-9 w-full rounded-none border-0 border-b border-[color:var(--color-input-border)] bg-transparent px-0 text-base text-foreground outline-none placeholder:text-[color:var(--color-subtlest)] focus:border-foreground',
        className,
      )}
      {...props}
    />
  )
}
