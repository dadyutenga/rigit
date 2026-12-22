import { useRef, type InputHTMLAttributes, type KeyboardEvent, type ReactNode, type SelectHTMLAttributes, type TextareaHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'

export function FullPageView({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cn('min-h-screen bg-background text-foreground', className)}>{children}</div>
}

export function ContextView({ title, children }: { title: string; children: ReactNode }) {
  return (
    <aside className="rounded-lg border border-border bg-card p-4 shadow-sm">
      <h2>{title}</h2>
      <div className="mt-3">{children}</div>
    </aside>
  )
}

export function SignInView({
  title,
  description,
  children,
}: {
  title: string
  description: string
  children: ReactNode
}) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-background px-4 py-12">
      <div className="w-full max-w-md rounded-xl border border-border bg-card p-8 shadow-sm">
        <p className="text-sm font-semibold text-accent-text">RigIT</p>
        <h1 className="mt-3">{title}</h1>
        <p className="mt-2 text-sm text-muted">{description}</p>
        <div className="signin-view mt-6">{children}</div>
      </div>
    </div>
  )
}

export function SettingsView({ title, description, children }: { title: string; description: string; children: ReactNode }) {
  return (
    <div className="space-y-6">
      <div>
        <h1>{title}</h1>
        <p className="mt-1 text-sm text-muted">{description}</p>
      </div>
      {children}
    </div>
  )
}

export function OverviewPage({
  title,
  description,
  actions,
  children,
}: {
  title: string
  description?: string
  actions?: ReactNode
  children: ReactNode
}) {
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1>{title}</h1>
          {description ? <p className="mt-1 text-sm text-muted">{description}</p> : null}
        </div>
        {actions}
      </div>
      {children}
    </div>
  )
}

export function DetailPage({
  title,
  description,
  actions,
  children,
}: {
  title: string
  description?: string
  actions?: ReactNode
  children: ReactNode
}) {
  return (
    <OverviewPage title={title} description={description} actions={actions}>
      {children}
    </OverviewPage>
  )
}

export function Box({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cn('rounded-lg border border-border bg-card p-4 shadow-sm', className)}>{children}</div>
}

export function Banner({
  tone = 'info',
  children,
}: {
  tone?: 'info' | 'caution' | 'critical'
  children: ReactNode
}) {
  const tones = {
    info: 'border-border bg-selected text-foreground',
    caution: 'banner-caution',
    critical: 'banner-critical',
  }
  return <div className={cn('border-b px-4 py-2 text-sm', tones[tone])}>{children}</div>
}

export function Badge({ children, tone = 'neutral' }: { children: ReactNode; tone?: 'neutral' | 'success' | 'warning' | 'danger' }) {
  return <span className={cn('lozenge', tone !== 'neutral' && `lozenge-${tone}`)}>{children}</span>
}

export function Chip({
  selected,
  children,
  onClick,
}: {
  selected?: boolean
  children: ReactNode
  onClick?: () => void
}) {
  return (
    <button type="button" className={selected ? 'tag tag-selected' : 'tag'} onClick={onClick}>
      {children}
    </button>
  )
}

export function Divider() {
  return <hr className="border-0 border-t border-border" />
}

export function Spinner({ label = 'Loading' }: { label?: string }) {
  return (
    <span className="loading-state" role="status" aria-live="polite">
      <span className="loading-spinner" aria-hidden="true" />
      {label}
    </span>
  )
}

export function Tabs({
  tabs,
  value,
  onChange,
  panelId,
}: {
  tabs: { id: string; label: string }[]
  value: string
  onChange: (id: string) => void
  panelId: string
}) {
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([])

  function move(from: number, delta: number) {
    const next = (from + delta + tabs.length) % tabs.length
    onChange(tabs[next].id)
    tabRefs.current[next]?.focus()
  }

  function onKeyDown(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    if (event.key === 'ArrowRight' || event.key === 'ArrowDown') {
      event.preventDefault()
      move(index, 1)
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') {
      event.preventDefault()
      move(index, -1)
    } else if (event.key === 'Home') {
      event.preventDefault()
      onChange(tabs[0].id)
      tabRefs.current[0]?.focus()
    } else if (event.key === 'End') {
      event.preventDefault()
      const last = tabs.length - 1
      onChange(tabs[last].id)
      tabRefs.current[last]?.focus()
    }
  }

  return (
    <div className="flex flex-wrap gap-1 border-b border-border" role="tablist">
      {tabs.map((tab, index) => {
        const selected = tab.id === value
        return (
          <button
            key={tab.id}
            ref={(node) => {
              tabRefs.current[index] = node
            }}
            id={`${panelId}-tab-${tab.id}`}
            type="button"
            role="tab"
            aria-selected={selected}
            aria-controls={panelId}
            tabIndex={selected ? 0 : -1}
            className={cn(
              '-mb-px border-b-2 px-3 py-2 text-sm',
              selected ? 'border-accent font-semibold text-accent-text' : 'border-transparent text-muted hover:text-foreground',
            )}
            onClick={() => onChange(tab.id)}
            onKeyDown={(event) => onKeyDown(event, index)}
          >
            {tab.label}
          </button>
        )
      })}
    </div>
  )
}

export function ButtonGroup({ children }: { children: ReactNode }) {
  return <div className="flex flex-wrap items-center gap-2">{children}</div>
}

export function SearchField({
  id,
  label,
  value,
  onChange,
  placeholder,
}: {
  id: string
  label: string
  value: string
  onChange: (value: string) => void
  placeholder?: string
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{label}</Label>
      <Input id={id} type="search" value={value} placeholder={placeholder} onChange={(event) => onChange(event.target.value)} />
    </div>
  )
}

export function Select({ className, children, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select className={cn('w-full', className)} {...props}>
      {children}
    </select>
  )
}

export function Switch({
  id,
  label,
  checked,
  onChange,
}: {
  id: string
  label: string
  checked: boolean
  onChange: (checked: boolean) => void
}) {
  return (
    <label htmlFor={id} className="flex items-center justify-between gap-3 text-sm">
      <span>{label}</span>
      <button
        id={id}
        type="button"
        role="switch"
        aria-checked={checked}
        className={cn('relative h-5 w-9 rounded-full transition-colors', checked ? 'bg-accent' : 'bg-neutral-hovered')}
        onClick={() => onChange(!checked)}
      >
        <span className={cn('absolute top-0.5 size-4 rounded-full bg-white shadow-sm transition-transform', checked ? 'left-4' : 'left-0.5')} />
      </button>
    </label>
  )
}

export function Checkbox({
  id,
  label,
  checked,
  onChange,
}: {
  id?: string
  label: string
  checked: boolean
  onChange: (checked: boolean) => void
}) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input id={id} type="checkbox" checked={checked} onChange={(event) => onChange(event.target.checked)} />
      {label}
    </label>
  )
}

export function TextField({
  label,
  ...props
}: InputHTMLAttributes<HTMLInputElement> & { label: string }) {
  const id = props.id ?? props.name
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{label}</Label>
      <Input id={id} {...props} />
    </div>
  )
}

export function TextAreaField({
  label,
  ...props
}: TextareaHTMLAttributes<HTMLTextAreaElement> & { label: string }) {
  const id = props.id ?? props.name
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{label}</Label>
      <Textarea id={id} {...props} />
    </div>
  )
}

export function List({ children }: { children: ReactNode }) {
  return <ul className="divide-y divide-border overflow-hidden rounded-lg border border-border bg-card">{children}</ul>
}

export function ListItem({ children, className }: { children: ReactNode; className?: string }) {
  return <li className={cn('px-4 py-3', className)}>{children}</li>
}

export function PropertyList({ items }: { items: { label: string; value: ReactNode }[] }) {
  return (
    <dl className="grid gap-3 sm:grid-cols-2">
      {items.map((item) => (
        <div key={item.label}>
          <dt className="text-xs font-semibold uppercase tracking-wide text-muted">{item.label}</dt>
          <dd className="mt-1 text-sm">{item.value}</dd>
        </div>
      ))}
    </dl>
  )
}

export function Code({ children }: { children: ReactNode }) {
  return <code className="rounded-md bg-neutral px-1.5 py-0.5 font-mono text-xs">{children}</code>
}

export function Inline({ children, className }: { children: ReactNode; className?: string }) {
  return <span className={cn('text-sm', className)}>{children}</span>
}

export function EmptyState({ children }: { children: ReactNode }) {
  return <p className="text-sm text-muted">{children}</p>
}
