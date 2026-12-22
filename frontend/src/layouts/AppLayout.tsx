import { useEffect, useState, type FormEvent } from 'react'
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { api, type ActivityEvent, type Reminder } from '@/lib/api'
import { useAuth } from '@/auth/AuthProvider'
import { OfflineBanner } from '@/components/OfflineBanner'
import { CommandPalette } from '@/components/CommandPalette'
import { QuickCapture } from '@/components/QuickCapture'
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

function activityHref(event: ActivityEvent) {
  if (!event.entity_id) return '/activity'
  if (event.entity_type === 'task') return `/tasks/${event.entity_id}`
  if (event.entity_type === 'knowledge') return `/knowledge/${event.entity_id}`
  if (event.entity_type === 'file') return '/library'
  return '/activity'
}

function navClass(isActive: boolean) {
  return cn(
    'block py-1 text-[0.95rem] text-muted hover:text-foreground',
    isActive && 'text-foreground underline decoration-2 underline-offset-4',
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
  const [recent, setRecent] = useState<ActivityEvent[]>([])

  useEffect(() => {
    const refreshChrome = () => {
      void api.listReminders(true).then(setReminders).catch(() => setReminders([]))
      void api.activity().then((activity) => setRecent(activity.slice(0, 4))).catch(() => setRecent([]))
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
    <div className="min-h-screen bg-background md:grid md:grid-cols-[200px_1fr]">
      <aside className="sticky top-0 hidden h-screen flex-col overflow-hidden px-6 py-8 md:flex">
        <p className="font-serif text-2xl leading-none tracking-tight">RigIT</p>
        <p className="mt-2 max-w-[160px] truncate text-sm text-muted">{user?.email}</p>

        <form className="mt-6" onSubmit={onSearch}>
          <label className="sr-only" htmlFor="desk-search">
            Search
          </label>
          <input
            id="desk-search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Search"
            className="h-8 w-full border-0 border-b border-[color:var(--color-input-border)] bg-transparent text-sm outline-none placeholder:text-[color:var(--color-subtlest)] focus:border-foreground"
          />
        </form>

        <div className="mt-6 min-h-0 flex-1 overflow-y-auto">
          <nav className="space-y-1">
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

          <p className="mt-6 text-sm text-muted">More</p>
          <nav className="mt-1 space-y-1">
            {workspace.map((link) => (
              <NavLink key={link.to} to={link.to} className={({ isActive }) => navClass(isActive)}>
                {link.label}
              </NavLink>
            ))}
          </nav>

          <p className="mt-6 text-sm text-muted">Just filed</p>
          <ul className="mt-1 space-y-2">
            {recent.length === 0 ? <li className="text-sm text-muted">Nothing filed yet.</li> : null}
            {recent.map((event) => (
              <li key={event.id}>
                <button type="button" className="w-full text-left text-sm hover:underline" onClick={() => navigate(activityHref(event))}>
                  <span className="block truncate">{event.title}</span>
                </button>
              </li>
            ))}
          </ul>
        </div>

        <div className="shrink-0 pt-4">
          {reminders.length > 0 ? (
            <div className="mb-3 space-y-2">
              <p className="text-sm text-danger">
                {reminders.length} reminder{reminders.length === 1 ? '' : 's'} due
              </p>
              {reminders.slice(0, 3).map((reminder) => (
                <div key={reminder.id} className="text-sm">
                  <p>{reminder.title}</p>
                  <div className="mt-1 flex gap-2">
                    <button type="button" className="underline" onClick={() => void api.updateReminder(reminder.id, { snooze_minutes: 30 }).then(() => api.listReminders(true).then(setReminders))}>
                      Snooze
                    </button>
                    <button type="button" className="underline" onClick={() => void api.updateReminder(reminder.id, { is_done: true }).then(() => api.listReminders(true).then(setReminders))}>
                      Dismiss
                    </button>
                  </div>
                </div>
              ))}
            </div>
          ) : null}
          <button type="button" className="text-sm underline underline-offset-4" onClick={() => setCaptureOpen(true)}>
            Write something down
          </button>
          <button type="button" onClick={() => void logout()} className="mt-3 block text-sm text-muted hover:text-foreground">
            Log out
          </button>
        </div>
      </aside>

      <div className="flex min-h-screen flex-col bg-card md:my-4 md:mr-4">
        <OfflineBanner />
        <header className="flex items-center gap-3 border-b border-border px-4 py-3 md:hidden">
          <p className="font-serif text-xl">RigIT</p>
          <form className="flex flex-1" onSubmit={onSearch}>
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search"
              aria-label="Search"
              className="h-8 w-full border-0 border-b border-[color:var(--color-input-border)] bg-transparent text-sm outline-none"
            />
          </form>
          <button type="button" className="text-sm text-muted" onClick={() => setPaletteOpen(true)}>
            Search
          </button>
          <button type="button" className="text-sm text-muted" onClick={() => void logout()}>
            Log out
          </button>
        </header>
        <main className="flex-1 px-5 py-8 pb-24 md:px-12 md:py-10 md:pb-10">
          <Outlet />
        </main>
        <nav className="fixed inset-x-0 bottom-0 grid grid-cols-5 border-t border-border bg-card md:hidden">
          {mobileLinks.map((link) => (
            <NavLink
              key={link.to}
              to={link.to}
              end={link.to === '/today'}
              className={({ isActive }) => cn('px-2 py-3 text-center text-sm text-muted', isActive && 'text-foreground underline underline-offset-4')}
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
    </div>
  )
}
