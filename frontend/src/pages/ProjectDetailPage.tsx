import { useEffect, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, type KnowledgeItem, type LibraryFile, type Project, type Task } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'

export function ProjectDetailPage() {
  const { id } = useParams()
  const [project, setProject] = useState<Project | null>(null)
  const [tasks, setTasks] = useState<Task[]>([])
  const [items, setItems] = useState<KnowledgeItem[]>([])
  const [files, setFiles] = useState<LibraryFile[]>([])

  async function load() {
    if (!id) return
    const [nextProject, nextTasks, nextItems, nextFiles] = await Promise.all([
      api.getProject(id),
      api.listTasks({ project_id: id }),
      api.listKnowledge({ project_id: id, summary: 'true', limit: '100' }),
      api.listFiles(),
    ])
    setProject(nextProject)
    setTasks(nextTasks)
    setItems(nextItems)
    setFiles(nextFiles.filter((file) => file.project_id === id))
  }

  useEffect(() => {
    void load()
  }, [id])

  if (!project) return <p className="text-sm text-muted">Loading project…</p>

  async function onSave(event: FormEvent) {
    event.preventDefault()
    if (!project) return
    setProject(await api.updateProject(project.id, project))
  }

  return (
    <div className="space-y-6">
      <Link to="/projects" className="text-sm text-muted">
        Back to projects
      </Link>
      <Card>
        <form className="space-y-3" onSubmit={onSave}>
          <Input value={project.name} onChange={(event) => setProject({ ...project, name: event.target.value })} />
          <Textarea value={project.description ?? ''} onChange={(event) => setProject({ ...project, description: event.target.value })} />
          <select className="w-full" value={project.status} onChange={(event) => setProject({ ...project, status: event.target.value as Project['status'] })}>
            <option value="active">Active</option>
            <option value="completed">Completed</option>
            <option value="archived">Archived</option>
          </select>
          <Button type="submit">Save project</Button>
        </form>
      </Card>
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <h2>Tasks</h2>
          <ul className="mt-3 space-y-2 text-sm">
            {tasks.map((task) => (
              <li key={task.id}>
                <Link className="hover:underline" to={`/tasks/${task.id}`}>
                  {task.title}
                </Link>
              </li>
            ))}
          </ul>
        </Card>
        <Card>
          <h2>Knowledge</h2>
          <ul className="mt-3 space-y-2 text-sm">
            {items.map((item) => (
              <li key={item.id}>
                <Link className="hover:underline" to={`/knowledge/${item.id}`}>
                  {item.title}
                </Link>
              </li>
            ))}
          </ul>
        </Card>
        <Card className="lg:col-span-2">
          <h2>Files</h2>
          <ul className="mt-3 space-y-2 text-sm">
            {files.length === 0 ? <li className="text-muted">No files linked to this project.</li> : null}
            {files.map((file) => (
              <li key={file.id}>
                <a className="hover:underline" href={`/api/v1/files/${file.id}/download`}>
                  {file.name}
                </a>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </div>
  )
}
