import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api, type Project } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'

export function ProjectsPage() {
  const [projects, setProjects] = useState<Project[]>([])
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')

  async function load() {
    setProjects(await api.listProjects())
  }

  useEffect(() => {
    void load()
  }, [])

  async function onCreate(event: FormEvent) {
    event.preventDefault()
    await api.createProject({ name, description })
    setName('')
    setDescription('')
    await load()
  }

  return (
    <div className="space-y-6">
      <div>
        <h1>Projects</h1>
        <p className="mt-1 text-sm text-muted">Work that belongs together.</p>
      </div>
      <Card>
        <form className="space-y-3" onSubmit={onCreate}>
          <div className="space-y-1">
            <Label htmlFor="project-name">Name</Label>
            <Input id="project-name" value={name} onChange={(event) => setName(event.target.value)} required />
          </div>
          <div className="space-y-1">
            <Label htmlFor="project-description">Description</Label>
            <Textarea id="project-description" value={description} onChange={(event) => setDescription(event.target.value)} />
          </div>
          <Button type="submit">Create project</Button>
        </form>
      </Card>
      <div className="grid gap-3">
        {projects.filter((project) => project.status !== 'archived').map((project) => (
          <Card key={project.id} className="flex items-center justify-between gap-3">
            <div>
              <Link to={`/projects/${project.id}`} className="font-medium">
                {project.name}
              </Link>
              <p className="mt-1 text-xs text-muted">{project.status}</p>
            </div>
            <Button size="sm" variant="ghost" onClick={() => void api.archiveProject(project.id).then(load)}>
              Archive
            </Button>
          </Card>
        ))}
      </div>
    </div>
  )
}
