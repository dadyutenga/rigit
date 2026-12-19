import type { TextareaHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export function Textarea({ className, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return (
    <textarea
      className={cn(
        'min-h-32 w-full rounded-none border-0 border-b border-[color:var(--color-input-border)] bg-transparent px-0 py-2 text-base text-foreground outline-none placeholder:text-[color:var(--color-subtlest)] focus:border-foreground',
        className,
      )}
      {...props}
    />
  )
}
