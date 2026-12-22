import { useEffect, useState, type FormEvent } from 'react'
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { api, type Reminder } from '@/lib/api'
import { useAuth } from '@/auth/AuthProvider'
import { OfflineBanner } from '@/components/OfflineBanner'
import { CommandPalette } from '@/components/CommandPalette'
import { QuickCapture } from '@/components/QuickCapture'
import { Banner, FullPageView } from '@/components/stripe/views'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const primary = [
  { to: '/today', label: 'Today' },
  { to: '/tasks', label: 'Tasks' },
  { to: '/knowledge', label: 'Notes' },
  { to: '/library', label: 'Files' },
  { to: '/projects', label: 'Projects' },
] as const

const workspace = [
  { to: '/media', label: 'Media' },
  { to: '/calendar', label: 'Calendar' },
  { to: '/journal', label: 'Journal' },
  { to: '/reading', label: 'Reading' },
  { to: '/goals', label: 'Goals' },
  { to: '/templates', label: 'Templates' },
  { to: '/activity', label: 'Activity' },
  { to: '/trash', label: 'Trash' },
  { to: '/archive', label: 'Archive' },
  { to: '/settings', label: 'Settings' },
]

const mobileLinks = [
  { to: '/today', label: 'Today' },
  { to: '/tasks', label: 'Tasks' },
  { to: '/knowledge', label: 'Notes' },
  { to: '/library', label: 'Files' },
  { to: '/settings', label: 'More' },
]

function navClass(isActive: boolean) {
  return cn(
    'block rounded-md px-2 py-1 text-sm text-muted hover:bg-neutral hover:text-foreground',
    isActive && 'bg-selected font-semibold text-accent-text',
  )
}

export function AppLayout({ landing = 'today' }: { landing?: 'today' | 'dashboard' }) {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [query, setQuery] = useState('')
  const [captureOpen, setCaptureOpen] = useState(false)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [reminders, setReminders] = useState<Reminder[]>([])

  useEffect(() => {
    const refreshChrome = () => {
      void api.listReminders(true).then(setReminders).catch(() => setReminders([]))
    }
    refreshChrome()
    window.addEventListener('rigit-data-changed', refreshChrome)

    function onKey(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        setPaletteOpen(true)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('keydown', onKey)
      window.removeEventListener('rigit-data-changed', refreshChrome)
    }
  }, [navigate, location.pathname])

  function onSearch(event: FormEvent) {
    event.preventDefault()
    navigate(`/search?q=${encodeURIComponent(query)}`)
  }

  return (
    <FullPageView className="md:grid md:grid-cols-[240px_1fr]">
      <aside className="sticky top-0 hidden h-screen flex-col overflow-hidden border-r border-border bg-card px-4 py-5 md:flex">
        <p className="px-2 text-lg font-semibold tracking-tight text-accent-text">RigIT</p>
        <p className="mt-1 max-w-[200px] truncate px-2 text-xs text-muted">{user?.email}</p>

        <form className="mt-4 px-1" onSubmit={onSearch}>
          <label className="sr-only" htmlFor="app-search">
            Search
          </label>
          <input
            id="app-search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Search"
            className="h-9 w-full rounded-md border border-[color:var(--color-input-border)] bg-background px-3 text-sm outline-none placeholder:text-[color:var(--color-subtlest)] focus:border-accent"
          />
        </form>

        <div className="mt-4 min-h-0 flex-1 overflow-y-auto">
          <nav className="space-y-0.5">
            {landing === 'dashboard' ? (
              <NavLink to="/" end className={({ isActive }) => navClass(isActive)}>
                Dashboard
              </NavLink>
            ) : null}
            {primary.map((link) => (
              <NavLink key={link.to} to={link.to} className={({ isActive }) => navClass(isActive)}>
                {link.label}
              </NavLink>
            ))}
          </nav>

          <p className="mt-5 px-2 text-xs font-semibold uppercase tracking-wide text-muted">More</p>
          <nav className="mt-1 space-y-0.5">
            {workspace.map((link) => (
              <NavLink key={link.to} to={link.to} className={({ isActive }) => navClass(isActive)}>
                {link.label}
              </NavLink>
            ))}
          </nav>

        </div>

        <div className="shrink-0 space-y-3 px-1 pt-4">
          {reminders.length > 0 ? (
            <Banner tone="critical">
              <p className="font-semibold">
                {reminders.length} reminder{reminders.length === 1 ? '' : 's'} due
              </p>
              {reminders.slice(0, 3).map((reminder) => (
                <div key={reminder.id} className="mt-2">
                  <p>{reminder.title}</p>
                  <div className="mt-1 flex gap-2">
                    <button type="button" className="text-accent-text" onClick={() => void api.updateReminder(reminder.id, { snooze_minutes: 30 }).then(() => api.listReminders(true).then(setReminders))}>
                      Snooze
                    </button>
                    <button type="button" className="text-accent-text" onClick={() => void api.updateReminder(reminder.id, { is_done: true }).then(() => api.listReminders(true).then(setReminders))}>
                      Dismiss
                    </button>
                  </div>
                </div>
              ))}
            </Banner>
          ) : null}
          <Button className="w-full" onClick={() => setCaptureOpen(true)}>
            Write something down
          </Button>
          <Button variant="outline" className="w-full" onClick={() => setPaletteOpen(true)}>
            Command palette
          </Button>
          <button type="button" onClick={() => void logout()} className="block w-full px-2 text-left text-sm text-muted hover:text-foreground">
            Log out
          </button>
        </div>
      </aside>

      <div className="flex min-h-screen flex-col">
        <OfflineBanner />
        <header className="flex flex-wrap items-center gap-3 border-b border-border bg-card px-4 py-3 md:hidden">
          <p className="font-semibold text-accent-text">RigIT</p>
          <form className="flex flex-1" onSubmit={onSearch}>
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search"
              aria-label="Search"
              className="h-9 w-full rounded-md border border-[color:var(--color-input-border)] bg-background px-3 text-sm outline-none"
            />
          </form>
          <button type="button" className="shrink-0 text-sm font-medium text-accent-text" onClick={() => setCaptureOpen(true)}>
            Write
          </button>
          <button type="button" className="shrink-0 text-sm text-muted" onClick={() => setPaletteOpen(true)}>
            Jump
          </button>
          <button type="button" className="shrink-0 text-sm text-muted" onClick={() => void logout()}>
            Log out
          </button>
        </header>
        <main className="flex-1 px-5 py-6 pb-24 md:px-8 md:py-8 md:pb-8">
          <Outlet />
        </main>
        <nav className="fixed inset-x-0 bottom-0 grid grid-cols-5 border-t border-border bg-card md:hidden">
          {mobileLinks.map((link) => (
            <NavLink
              key={link.to}
              to={link.to}
              end={link.to === '/today'}
              className={({ isActive }) => cn('px-2 py-3 text-center text-sm text-muted', isActive && 'font-semibold text-accent-text')}
            >
              {link.label}
            </NavLink>
          ))}
        </nav>
      </div>
      <QuickCapture
        open={captureOpen}
        onOpenChange={setCaptureOpen}
        onCreated={() => window.dispatchEvent(new Event('rigit-data-changed'))}
      />
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </FullPageView>
  )
}
