import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api, type DashboardData, type RecommendationData } from '@/lib/api'
import { todayISO, formatDate } from '@/lib/dates'
import { Box, OverviewPage } from '@/components/stripe/views'
import { Button } from '@/components/ui/button'
import { LoadingState } from '@/components/LoadingState'

export function DashboardPage() {
  const [data, setData] = useState<DashboardData | null>(null)
  const [suggestions, setSuggestions] = useState<RecommendationData | null>(null)
  const [error, setError] = useState('')
  const [line, setLine] = useState('')
  const [saved, setSaved] = useState('')
  const [pending, setPending] = useState(false)

  async function load() {
    try {
      const [dashboard, recommendations] = await Promise.all([api.dashboard(todayISO()), api.recommendations()])
      setData(dashboard)
      setSuggestions(recommendations)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not load today. Refresh the page and try again.')
    }
  }

  useEffect(() => {
    void load()
  }, [])

  async function keep(kind: 'task' | 'note') {
    const title = line.trim()
    if (!title) return
    setPending(true)
    setError('')
    try {
      if (kind === 'task') await api.createTask({ title })
      else await api.createKnowledge({ type: 'note', title })
      setLine('')
      setSaved(kind === 'task' ? 'Kept as a task.' : 'Kept as a note.')
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not keep that. Try again.')
    } finally {
      setPending(false)
    }
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    void keep('task')
  }

  if (error && !data) return <p className="text-danger">{error}</p>
  if (!data) return <LoadingState label="Opening today…" />

  return (
    <OverviewPage title="Dashboard" description="Capture a line, then review what is due.">
      <form onSubmit={onSubmit}>
        <label className="sr-only" htmlFor="write-line">
          Write it down
        </label>
        <input
          id="write-line"
          className="write-line"
          value={line}
          onChange={(event) => {
            setLine(event.target.value)
            setSaved('')
          }}
          placeholder="Write a task or a note"
        />
        <div className="mt-3 flex flex-wrap items-center gap-4">
          <Button type="submit" disabled={pending || !line.trim()}>
            Keep as task
          </Button>
          <Button type="button" variant="outline" disabled={pending || !line.trim()} onClick={() => void keep('note')}>
            Keep as note
          </Button>
          {saved ? <p className="text-sm text-muted">{saved}</p> : null}
        </div>
        {error ? <p className="mt-2 text-sm text-danger">{error}</p> : null}
      </form>

      <Box>
        <h2>Due today</h2>
        <TaskList tasks={data.today_tasks} empty="Nothing is due today. Write a task above if something should be." />
      </Box>

      <Box>
        <h2>Overdue</h2>
        {data.overdue_tasks.length === 0 ? (
          <p className="mt-3 text-muted">Nothing is overdue.</p>
        ) : (
          <ul className="mt-3 space-y-2">
            {data.overdue_tasks.map((task) => (
              <li key={task.id} className="flex items-baseline justify-between gap-4 py-1.5">
                <Link to={`/tasks/${task.id}`}>{task.title}</Link>
                <span className="text-sm text-danger">{formatDate(task.due_date)}</span>
              </li>
            ))}
          </ul>
        )}
      </Box>

      {suggestions && suggestions.next_actions.length > 0 ? (
        <Box>
          <h2>Worth doing next</h2>
          <ul className="mt-3 space-y-2">
            {suggestions.next_actions.map((task) => (
              <li key={task.id} className="py-1.5">
                <Link to={`/tasks/${task.id}`}>{task.title}</Link>
              </li>
            ))}
          </ul>
        </Box>
      ) : null}

      <Box>
        <h2>Recently kept</h2>
        {data.recent_items.length === 0 ? (
          <p className="mt-3">
            Nothing kept yet.{' '}
            <Link to="/knowledge/new">Write a note</Link>
          </p>
        ) : (
          <ul className="mt-3">
            {data.recent_items.map((item) => (
              <li key={item.id} className="flex items-baseline justify-between gap-4 py-1.5">
                <Link to={`/knowledge/${item.id}`}>{item.title}</Link>
                <span className="text-sm text-muted">{item.type}</span>
              </li>
            ))}
          </ul>
        )}
      </Box>

      {data.active_projects.length > 0 ? (
        <Box>
          <h2>Open projects</h2>
          <ul className="mt-3">
            {data.active_projects.map((project) => (
              <li key={project.id} className="py-1.5">
                <Link to={`/projects/${project.id}`}>{project.name}</Link>
              </li>
            ))}
          </ul>
        </Box>
      ) : null}
    </OverviewPage>
  )
}

function TaskList({ tasks, empty }: { tasks: DashboardData['today_tasks']; empty: string }) {
  if (tasks.length === 0) return <p className="mt-3 text-muted">{empty}</p>
  return (
    <ul className="mt-3">
      {tasks.map((task) => (
        <li key={task.id} className="flex items-baseline justify-between gap-4 py-1.5">
          <Link to={`/tasks/${task.id}`}>{task.title}</Link>
          <span className="text-sm text-muted">{formatDate(task.due_date)}</span>
        </li>
      ))}
    </ul>
  )
}
