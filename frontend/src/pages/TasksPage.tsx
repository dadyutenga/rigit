import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api, type Project, type Tag, type Task } from '@/lib/api'
import { formatDate, todayISO } from '@/lib/dates'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { TagPicker } from '@/components/TagPicker'
import { Label } from '@/components/ui/label'
import { Lozenge, formatStatus, statusTone } from '@/components/ui/lozenge'

export function TasksPage() {
  const [params, setParams] = useSearchParams()
  const view = params.get('view') ?? 'all'
  const [tasks, setTasks] = useState<Task[]>([])
  const [projects, setProjects] = useState<Project[]>([])
  const [tags, setTags] = useState<Tag[]>([])
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [priority, setPriority] = useState('medium')
  const [dueDate, setDueDate] = useState('')
  const [projectId, setProjectId] = useState('')
  const [tagIds, setTagIds] = useState<string[]>([])
  const [error, setError] = useState('')

  const filters = useMemo(() => {
    const today = todayISO()
    if (view === 'today') return { due_on: today }
    if (view === 'upcoming') return { due_after: today }
    return {}
  }, [view])

  async function load() {
    const [nextTasks, nextProjects, nextTags] = await Promise.all([
      api.listTasks(filters),
      api.listProjects(),
      api.listTags(),
    ])
    setTasks(nextTasks)
    setProjects(nextProjects.filter((project) => project.status !== 'archived'))
    setTags(nextTags)
  }

  useEffect(() => {
    void load().catch((err) => setError(err instanceof Error ? err.message : 'Could not load tasks'))
  }, [filters])

  async function onCreate(event: FormEvent) {
    event.preventDefault()
    await api.createTask({
      title,
      description: description || null,
      priority,
      due_date: dueDate || null,
      project_id: projectId || null,
      tag_ids: tagIds,
    })
    setTitle('')
    setDescription('')
    setDueDate('')
    setTagIds([])
    await load()
  }

  async function toggleDone(task: Task) {
    await api.updateTask(task.id, { status: task.status === 'done' ? 'todo' : 'done' })
    await load()
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1>Tasks</h1>
          <p className="mt-1 text-sm text-muted">Work you still need to finish.</p>
        </div>
        <div className="flex gap-2">
          {[
            ['all', 'All'],
            ['today', 'Today'],
            ['upcoming', 'Upcoming'],
            ['board', 'Board'],
          ].map(([item, label]) => (
            <Button
              key={item}
              size="sm"
              variant={view === item ? 'selected' : 'outline'}
              onClick={() => setParams(item === 'all' ? {} : { view: item })}
            >
              {label}
            </Button>
          ))}
        </div>
      </div>

      <Card>
        <form className="grid gap-3 md:grid-cols-2" onSubmit={onCreate}>
          <div className="space-y-1">
            <Label htmlFor="task-title">Title</Label>
            <Input id="task-title" value={title} onChange={(event) => setTitle(event.target.value)} required />
          </div>
          <div className="space-y-1">
            <Label htmlFor="task-due">Due date</Label>
            <Input id="task-due" type="date" value={dueDate} onChange={(event) => setDueDate(event.target.value)} />
          </div>
          <div className="space-y-1">
            <Label htmlFor="task-priority">Priority</Label>
            <select id="task-priority" className="w-full" value={priority} onChange={(event) => setPriority(event.target.value)}>
              <option value="low">Low</option>
              <option value="medium">Medium</option>
              <option value="high">High</option>
              <option value="urgent">Urgent</option>
            </select>
          </div>
          <div className="space-y-1">
            <Label htmlFor="task-project">Project</Label>
            <select id="task-project" className="w-full" value={projectId} onChange={(event) => setProjectId(event.target.value)}>
              <option value="">No project</option>
              {projects.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-1 md:col-span-2">
            <Label htmlFor="task-description">Description</Label>
            <Textarea id="task-description" value={description} onChange={(event) => setDescription(event.target.value)} />
          </div>
          <div className="md:col-span-2">
            <TagPicker tags={tags} selected={tagIds} onChange={setTagIds} onCreated={(tag) => setTags((current) => [...current, tag])} />
          </div>
          <Button type="submit" className="w-fit">Create task</Button>
        </form>
      </Card>

      {error ? <p className="text-sm text-danger">{error}</p> : null}
      {view === 'board' ? (
        <div className="grid gap-8 md:grid-cols-3">
          {(['todo', 'in_progress', 'done'] as Task['status'][]).map((status) => (
            <div key={status}>
              <h2 className="mb-3">{formatStatus(status)}</h2>
              <div className="space-y-4">
                {tasks
                  .filter((task) => task.status === status && !task.parent_id)
                  .map((task) => (
                    <div key={task.id}>
                      <Link to={`/tasks/${task.id}`} className="text-sm font-medium">
                        {task.title}
                      </Link>
                      <div className="mt-2 flex gap-2">
                        {status !== 'todo' ? (
                          <Button size="sm" variant="ghost" onClick={() => void api.updateTask(task.id, { status: status === 'done' ? 'in_progress' : 'todo' }).then(load)}>
                            Back
                          </Button>
                        ) : null}
                        {status !== 'done' ? (
                          <Button size="sm" variant="outline" onClick={() => void api.updateTask(task.id, { status: status === 'todo' ? 'in_progress' : 'done' }).then(load)}>
                            Move
                          </Button>
                        ) : null}
                      </div>
                    </div>
                  ))}
              </div>
            </div>
          ))}
        </div>
      ) : (
      <div className="space-y-3">
        {tasks.filter((task) => !task.parent_id).map((task) => (
          <Card key={task.id} className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
            <div>
              <Link to={`/tasks/${task.id}`} className="font-medium">
                {task.title}
              </Link>
              <p className="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted">
                <Lozenge tone={statusTone(task.status)}>{formatStatus(task.status)}</Lozenge>
                <Lozenge tone={statusTone(task.priority)}>{task.priority}</Lozenge>
                {task.due_date ? <span>{formatDate(task.due_date)}</span> : null}
              </p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" onClick={() => void toggleDone(task)}>
                {task.status === 'done' ? 'Reopen' : 'Complete'}
              </Button>
              <Button size="sm" variant="ghost" onClick={() => void api.archiveTask(task.id).then(load)}>
                Archive
              </Button>
            </div>
          </Card>
        ))}
      </div>
      )}
    </div>
  )
}
