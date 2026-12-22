import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, type SearchHit } from '@/lib/api'
import { todayISO } from '@/lib/dates'

const pages = [
  { label: 'Today', to: '/today' },
  { label: 'Dashboard', to: '/dashboard' },
  { label: 'Tasks', to: '/tasks' },
  { label: 'Notes', to: '/knowledge' },
  { label: 'Files', to: '/library' },
  { label: 'Journal', to: '/journal' },
  { label: 'Goals', to: '/goals' },
  { label: 'Settings', to: '/settings' },
  { label: 'Search', to: '/search' },
]

function hitPath(hit: SearchHit) {
  if (hit.kind === 'task') return `/tasks/${hit.id}`
  if (hit.kind === 'knowledge') return `/knowledge/${hit.id}`
  if (hit.kind === 'project') return `/projects/${hit.id}`
  if (hit.kind === 'file') return '/library'
  if (hit.kind === 'journal') return '/journal'
  if (hit.kind === 'reading') return '/reading'
  if (hit.kind === 'goal') return '/goals'
  return '/search'
}

export function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const [hits, setHits] = useState<SearchHit[]>([])
  const [active, setActive] = useState(0)

  const actions = useMemo(
    () => [
      { label: 'New Task', run: () => navigate('/tasks') },
      { label: 'New Note', run: () => navigate('/knowledge') },
      { label: "Add to Today's Journal", run: () => navigate('/journal') },
      { label: 'Upload File', run: () => navigate('/library') },
    ],
    [navigate],
  )

  const rows = useMemo(() => {
    const q = query.trim().toLowerCase()
    const nav = pages.filter((page) => !q || page.label.toLowerCase().includes(q)).map((page) => ({
      key: page.to,
      label: page.label,
      hint: 'Go',
      run: () => navigate(page.to),
    }))
    const found = hits.map((hit) => ({
      key: `${hit.kind}-${hit.id}`,
      label: hit.title,
      hint: hit.kind,
      run: () => navigate(hitPath(hit)),
    }))
    const quick = actions
      .filter((action) => !q || action.label.toLowerCase().includes(q))
      .map((action) => ({ key: action.label, label: action.label, hint: 'Action', run: action.run }))
    return [...quick, ...nav, ...found]
  }, [actions, hits, navigate, query])

  useEffect(() => {
    if (!open) return
    setQuery('')
    setHits([])
    setActive(0)
  }, [open])

  useEffect(() => {
    if (!open) return
    const q = query.trim()
    if (!q) {
      setHits([])
      return
    }
    const handle = window.setTimeout(() => {
      void api.search(q).then(setHits).catch(() => setHits([]))
    }, 200)
    return () => window.clearTimeout(handle)
  }, [open, query])

  useEffect(() => {
    setActive(0)
  }, [query, hits])

  if (!open) return null

  function choose(index: number) {
    const row = rows[index]
    if (!row) return
    row.run()
    onClose()
  }

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center bg-black/30 px-4 pt-24" onClick={onClose}>
      <div
        className="w-full max-w-xl rounded-lg border border-border bg-card p-3 shadow-lg"
        role="dialog"
        aria-label="Command palette"
        onClick={(event) => event.stopPropagation()}
      >
        <input
          autoFocus
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Search or jump"
          aria-label="Command palette search"
          className="h-10 w-full rounded-md border border-[color:var(--color-input-border)] bg-background px-3 text-sm outline-none focus:border-accent"
          onKeyDown={(event) => {
            if (event.key === 'Escape') onClose()
            if (event.key === 'ArrowDown') {
              event.preventDefault()
              setActive((value) => Math.min(rows.length - 1, value + 1))
            }
            if (event.key === 'ArrowUp') {
              event.preventDefault()
              setActive((value) => Math.max(0, value - 1))
            }
            if (event.key === 'Enter') {
              event.preventDefault()
              choose(active)
            }
          }}
        />
        <ul className="mt-2 max-h-80 overflow-auto">
          {rows.map((row, index) => (
            <li key={row.key}>
              <button
                type="button"
                className={`flex w-full items-center justify-between rounded-md px-2 py-2 text-left text-sm ${index === active ? 'bg-selected text-accent-text' : ''}`}
                onMouseEnter={() => setActive(index)}
                onClick={() => choose(index)}
              >
                <span>{row.label}</span>
                <span className="text-xs text-muted">{row.hint}</span>
              </button>
            </li>
          ))}
        </ul>
        <p className="mt-2 text-xs text-muted">Today is {todayISO()}. Esc closes.</p>
      </div>
    </div>
  )
}
