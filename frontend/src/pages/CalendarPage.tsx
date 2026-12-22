import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type Reminder, type Task } from '@/lib/api'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'

function monthValue(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`
}

export function CalendarPage() {
  const [cursor, setCursor] = useState(() => new Date())
  const [view, setView] = useState<'month' | 'week' | 'day'>('month')
  const [tasks, setTasks] = useState<Task[]>([])
  const [reminders, setReminders] = useState<Reminder[]>([])
  const [pendingDelete, setPendingDelete] = useState<Reminder | null>(null)
  const month = monthValue(cursor)

  useEffect(() => {
    void api.calendar(month).then((data) => setTasks(data.tasks))
    void api.listReminders().then(setReminders)
  }, [month])

  const days = useMemo(() => {
    const first = new Date(cursor.getFullYear(), cursor.getMonth(), 1)
    const startOffset = first.getDay()
    const total = new Date(cursor.getFullYear(), cursor.getMonth() + 1, 0).getDate()
    return { startOffset, total }
  }, [cursor])

  const byDay = useMemo(() => {
    const map = new Map<string, Task[]>()
    for (const task of tasks) {
      if (!task.due_date) continue
      map.set(task.due_date, [...(map.get(task.due_date) ?? []), task])
    }
    return map
  }, [tasks])

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1>Calendar</h1>
          <p className="mt-1 text-sm">Tasks with due dates, plus an iCal feed for other calendar apps.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {(['month', 'week', 'day'] as const).map((item) => (
            <Button key={item} size="sm" variant={view === item ? 'selected' : 'outline'} onClick={() => setView(item)}>
              {item === 'month' ? 'Month' : item === 'week' ? 'Week' : 'Day'}
            </Button>
          ))}
          <Button variant="outline" size="sm" onClick={() => setCursor(new Date(cursor.getFullYear(), cursor.getMonth() - 1, 1))}>
            Previous
          </Button>
          <Button variant="outline" size="sm" onClick={() => setCursor(new Date())}>
            Today
          </Button>
          <Button variant="outline" size="sm" onClick={() => setCursor(new Date(cursor.getFullYear(), cursor.getMonth() + 1, 1))}>
            Next
          </Button>
          <a href="/api/v1/calendar.ics">
            <Button size="sm">Download iCal</Button>
          </a>
        </div>
      </div>
      {view !== 'month' ? (
        <Card>
          <h2 className="mb-4">{view === 'day' ? cursor.toDateString() : 'This week'}</h2>
          <ul className="space-y-2 text-sm">
            {tasks
              .filter((task) => {
                if (!task.due_date) return false
                if (view === 'day') return task.due_date === `${cursor.getFullYear()}-${String(cursor.getMonth() + 1).padStart(2, '0')}-${String(cursor.getDate()).padStart(2, '0')}`
                const start = new Date(cursor)
                start.setDate(cursor.getDate() - cursor.getDay())
                const end = new Date(start)
                end.setDate(start.getDate() + 6)
                const due = new Date(`${task.due_date}T00:00:00`)
                return due >= start && due <= end
              })
              .map((task) => (
                <li key={task.id}>
                  <Link to={`/tasks/${task.id}`} className="hover:underline">
                    {task.title}
                  </Link>
                  <span className="ml-2 text-xs text-muted">{task.due_date}</span>
                </li>
              ))}
          </ul>
        </Card>
      ) : (
      <Card>
        <h2 className="mb-4">
          {cursor.toLocaleString(undefined, { month: 'long', year: 'numeric' })}
        </h2>
        <div className="grid grid-cols-7 gap-2 text-xs text-muted">
          {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map((day) => (
            <div key={day}>{day}</div>
          ))}
        </div>
        <div className="mt-2 grid grid-cols-7 gap-2">
          {Array.from({ length: days.startOffset }).map((_, index) => (
            <div key={`empty-${index}`} />
          ))}
          {Array.from({ length: days.total }).map((_, index) => {
            const day = index + 1
            const key = `${month}-${String(day).padStart(2, '0')}`
            const items = byDay.get(key) ?? []
            return (
              <div key={key} className="min-h-24 rounded-md border border-border p-2">
                <p className="text-xs text-muted">{day}</p>
                <ul className="mt-1 space-y-1">
                  {items.map((task) => (
                    <li key={task.id}>
                      <Link to={`/tasks/${task.id}`} className="block truncate text-xs">
                        {task.title}
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            )
          })}
        </div>
      </Card>
      )}
      <Card className="space-y-3">
        <h2>Reminders</h2>
        {reminders.length === 0 ? <p className="text-sm text-muted">No reminders.</p> : null}
        {reminders.map((reminder) => (
          <div key={reminder.id} className="flex flex-wrap items-center justify-between gap-2 text-sm">
            <span>
              {reminder.title}
              <span className="ml-2 text-xs text-muted">{reminder.remind_at}</span>
            </span>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" onClick={() => void api.updateReminder(reminder.id, { snooze_minutes: 30 }).then(() => api.listReminders().then(setReminders))}>
                Snooze
              </Button>
              <Button size="sm" variant="ghost" onClick={() => setPendingDelete(reminder)}>
                Delete
              </Button>
            </div>
          </div>
        ))}
      </Card>
      {pendingDelete ? (
        <ConfirmDialog
          title="Delete reminder"
          body={`Delete “${pendingDelete.title}”?`}
          onCancel={() => setPendingDelete(null)}
          onConfirm={() => {
            void api.deleteReminder(pendingDelete.id).then(() => {
              setPendingDelete(null)
              return api.listReminders().then(setReminders)
            })
          }}
        />
      ) : null}
    </div>
  )
}
