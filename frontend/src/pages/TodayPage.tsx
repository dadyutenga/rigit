import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type TodayData } from '@/lib/api'
import { todayISO } from '@/lib/dates'
import { Badge, OverviewPage, Spinner } from '@/components/stripe/views'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Textarea } from '@/components/ui/textarea'

export function TodayPage() {
  const [data, setData] = useState<TodayData | null>(null)
  const [journal, setJournal] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState('')

  async function load() {
    try {
      const next = await api.today(todayISO())
      setData(next)
      setJournal(next.journal.content ?? '')
      setError('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not load today.')
    }
  }

  useEffect(() => {
    void load()
    const refresh = () => {
      void load()
    }
    window.addEventListener('rigit-data-changed', refresh)
    return () => window.removeEventListener('rigit-data-changed', refresh)
  }, [])

  if (!data) return error ? <p className="text-sm text-danger">{error}</p> : <Spinner label="Loading today" />

  return (
    <OverviewPage title="Today" description={data.date}>
      {error ? <p className="text-sm text-danger">{error}</p> : null}
      <Card className="space-y-3">
        <h2>Due and overdue</h2>
        {[...data.overdue_tasks, ...data.due_tasks].length === 0 ? <p className="text-sm text-muted">Nothing due.</p> : null}
        {[...data.overdue_tasks, ...data.due_tasks].map((task) => (
          <label key={task.id} className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={task.status === 'done'}
              onChange={() => void api.updateTask(task.id, { status: task.status === 'done' ? 'todo' : 'done' }).then(load)}
            />
            <Link to={`/tasks/${task.id}`}>{task.title}</Link>
            {data.overdue_tasks.some((item) => item.id === task.id) ? <Badge tone="danger">Overdue</Badge> : <Badge>Due today</Badge>}
          </label>
        ))}
      </Card>
      <Card className="space-y-3">
        <h2>Reminders</h2>
        {data.reminders.length === 0 ? <p className="text-sm text-muted">No reminders waiting.</p> : null}
        {data.reminders.map((reminder) => (
          <div key={reminder.id} className="flex flex-wrap items-center justify-between gap-2 text-sm">
            <span>{reminder.title}</span>
            <div className="flex gap-2">
              <Button
                size="sm"
                variant="outline"
                onClick={() =>
                  void api.updateReminder(reminder.id, { snooze_minutes: 30 }).then(() => {
                    window.dispatchEvent(new Event('rigit-data-changed'))
                    return load()
                  })
                }
              >
                Snooze 30m
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() =>
                  void api.updateReminder(reminder.id, { is_done: true }).then(() => {
                    window.dispatchEvent(new Event('rigit-data-changed'))
                    return load()
                  })
                }
              >
                Dismiss
              </Button>
            </div>
          </div>
        ))}
      </Card>
      <Card className="space-y-3">
        <h2>Goals</h2>
        {data.goals.length === 0 ? <p className="text-sm text-muted">No active goals.</p> : null}
        {data.goals.map((goal) => (
          <p key={goal.id} className="text-sm">
            <Link to="/goals">{goal.title}</Link>
            <span className="text-muted">
              {' '}
              {goal.done_count}/{goal.total_count} milestones
            </span>
          </p>
        ))}
      </Card>
      <Card className="space-y-3">
        <h2>Journal</h2>
        {data.journal.prompt && !journal ? <p className="text-sm text-muted">{data.journal.prompt}</p> : null}
        <Textarea value={journal} onChange={(event) => setJournal(event.target.value)} rows={6} />
        <Button
          onClick={() =>
            void api.saveJournal(data.date, journal).then(() => {
              setSaved('Journal saved.')
              return load()
            })
          }
        >
          Save journal
        </Button>
        {saved ? <p className="text-sm text-muted">{saved}</p> : null}
      </Card>
    </OverviewPage>
  )
}
