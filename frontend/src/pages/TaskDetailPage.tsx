import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, type ChecklistItem, type Project, type Tag, type Task } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { TagPicker } from '@/components/TagPicker'

export function TaskDetailPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [task, setTask] = useState<Task | null>(null)
  const [projects, setProjects] = useState<Project[]>([])
  const [tags, setTags] = useState<Tag[]>([])
  const [tagIds, setTagIds] = useState<string[]>([])
  const [checklist, setChecklist] = useState<ChecklistItem[]>([])
  const [subtasks, setSubtasks] = useState<Task[]>([])
  const [events, setEvents] = useState<{ id: string; kind: string; detail: string | null; created_at: string }[]>([])
  const [checkTitle, setCheckTitle] = useState('')
  const [subtaskTitle, setSubtaskTitle] = useState('')
  const [reminderAt, setReminderAt] = useState('')

  async function load(taskId: string) {
    const [nextTask, nextProjects, nextTags, nextChecklist, nextSubtasks, nextEvents] = await Promise.all([
      api.getTask(taskId),
      api.listProjects(),
      api.listTags(),
      api.listChecklist(taskId),
      api.listSubtasks(taskId),
      api.taskEvents(taskId),
    ])
    setTask(nextTask)
    setTagIds(nextTask.tags.map((tag) => tag.id))
    setProjects(nextProjects)
    setTags(nextTags)
    setChecklist(nextChecklist)
    setSubtasks(nextSubtasks)
    setEvents(nextEvents)
  }

  useEffect(() => {
    if (!id) return
    void load(id)
  }, [id])

  if (!task) return <p className="text-sm text-muted">Loading task…</p>

  async function onSave(event: FormEvent) {
    event.preventDefault()
    if (!task) return
    const updated = await api.updateTask(task.id, {
      title: task.title,
      description: task.description,
      status: task.status,
      priority: task.priority,
      due_date: task.due_date,
      due_at: task.due_at,
      recurrence: task.recurrence ?? 'none',
      recurrence_rule: task.recurrence === 'custom' ? task.recurrence_rule ?? 'every:2:weeks' : null,
      project_id: task.project_id,
      tag_ids: tagIds,
    })
    setTask(updated)
    await load(task.id)
  }

  return (
    <div className="space-y-4">
      <Link to="/tasks" className="text-sm text-muted">
        Back to tasks
      </Link>
      <Card>
        <form className="space-y-3" onSubmit={onSave}>
          <Input value={task.title} onChange={(event) => setTask({ ...task, title: event.target.value })} />
          <Textarea value={task.description ?? ''} onChange={(event) => setTask({ ...task, description: event.target.value })} />
          <div className="grid gap-3 md:grid-cols-2">
            <select className="w-full" value={task.status} onChange={(event) => setTask({ ...task, status: event.target.value as Task['status'] })}>
              <option value="todo">Todo</option>
              <option value="in_progress">In progress</option>
              <option value="done">Done</option>
            </select>
            <select className="w-full" value={task.priority} onChange={(event) => setTask({ ...task, priority: event.target.value as Task['priority'] })}>
              <option value="low">Low</option>
              <option value="medium">Medium</option>
              <option value="high">High</option>
              <option value="urgent">Urgent</option>
            </select>
            <Input type="date" value={task.due_date ?? ''} onChange={(event) => setTask({ ...task, due_date: event.target.value || null })} />
            <Input type="datetime-local" value={task.due_at ? task.due_at.slice(0, 16) : ''} onChange={(event) => setTask({ ...task, due_at: event.target.value || null })} />
            <select className="w-full" value={task.recurrence ?? 'none'} onChange={(event) => setTask({ ...task, recurrence: event.target.value })}>
              <option value="none">Does not repeat</option>
              <option value="daily">Daily</option>
              <option value="weekly">Weekly</option>
              <option value="monthly">Monthly</option>
              <option value="custom">Custom</option>
            </select>
            {task.recurrence === 'custom' ? (
              <Input
                value={task.recurrence_rule ?? 'every:2:weeks'}
                onChange={(event) => setTask({ ...task, recurrence_rule: event.target.value })}
                aria-label="Custom recurrence rule"
              />
            ) : null}
            <select className="w-full" value={task.project_id ?? ''} onChange={(event) => setTask({ ...task, project_id: event.target.value || null })}>
              <option value="">No project</option>
              {projects.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
          </div>
          <TagPicker tags={tags} selected={tagIds} onChange={setTagIds} onCreated={(tag) => setTags((current) => [...current, tag])} />
          <div className="flex gap-2">
            <Button type="submit">Save</Button>
            <Button type="button" variant="outline" onClick={() => void api.archiveTask(task.id).then(() => navigate('/tasks'))}>
              Archive
            </Button>
          </div>
        </form>
      </Card>

      <div className="grid gap-4 lg:grid-cols-2">
        <Card className="space-y-3">
          <h2>Checklist</h2>
          {checklist.map((item) => (
            <label key={item.id} className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={item.is_done} onChange={(event) => void api.updateChecklistItem(item.id, { is_done: event.target.checked }).then(() => load(task.id))} />
              {item.title}
            </label>
          ))}
          <form
            className="flex gap-2"
            onSubmit={(event) => {
              event.preventDefault()
              if (!checkTitle.trim()) return
              void api.addChecklistItem(task.id, checkTitle.trim()).then(() => {
                setCheckTitle('')
                return load(task.id)
              })
            }}
          >
            <Input value={checkTitle} onChange={(event) => setCheckTitle(event.target.value)} placeholder="Checklist item" />
            <Button type="submit" size="sm">
              Add
            </Button>
          </form>
        </Card>
        <Card className="space-y-3">
          <h2>Subtasks</h2>
          <ul className="space-y-1 text-sm">
            {subtasks.map((item) => (
              <li key={item.id}>
                <Link className="hover:underline" to={`/tasks/${item.id}`}>
                  {item.title}
                </Link>
              </li>
            ))}
          </ul>
          <form
            className="flex gap-2"
            onSubmit={(event) => {
              event.preventDefault()
              if (!subtaskTitle.trim()) return
              void api.createTask({ title: subtaskTitle.trim(), parent_id: task.id, project_id: task.project_id }).then(() => {
                setSubtaskTitle('')
                return load(task.id)
              })
            }}
          >
            <Input value={subtaskTitle} onChange={(event) => setSubtaskTitle(event.target.value)} placeholder="Subtask" />
            <Button type="submit" size="sm">
              Add
            </Button>
          </form>
        </Card>
        <Card className="space-y-3">
          <h2>Reminder</h2>
          <Input type="datetime-local" value={reminderAt} onChange={(event) => setReminderAt(event.target.value)} />
          <Button
            size="sm"
            onClick={() => {
              if (!reminderAt) return
              void api.createReminder({ title: task.title, remind_at: reminderAt, task_id: task.id })
            }}
          >
            Set reminder
          </Button>
        </Card>
        <Card>
          <h2>History</h2>
          <ul className="mt-2 space-y-1 text-sm text-muted">
            {events.map((event) => (
              <li key={event.id}>
                {event.kind}
                {event.detail ? `, ${event.detail}` : ''}, {new Date(event.created_at).toLocaleString()}
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </div>
  )
}
