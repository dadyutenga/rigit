import { useEffect, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, type Template } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'

export function TemplatesPage() {
  const navigate = useNavigate()
  const [templates, setTemplates] = useState<Template[]>([])
  const [kind, setKind] = useState('note')
  const [name, setName] = useState('')
  const [content, setContent] = useState('')

  async function load() {
    setTemplates(await api.listTemplates())
  }

  useEffect(() => {
    void load()
  }, [])

  async function onCreate(event: FormEvent) {
    event.preventDefault()
    await api.createTemplate({ kind, name, content })
    setName('')
    setContent('')
    await load()
  }

  async function applyTemplate(template: Template) {
    if (template.kind === 'note') {
      const item = await api.createKnowledge({ type: 'note', title: template.name, content: template.content })
      navigate(`/knowledge/${item.id}`)
      return
    }
    if (template.kind === 'task') {
      const task = await api.createTask({ title: template.name, description: template.content })
      navigate(`/tasks/${task.id}`)
      return
    }
    const project = await api.createProject({ name: template.name, description: template.content })
    navigate(`/projects/${project.id}`)
  }

  return (
    <div className="space-y-6">
      <div>
        <h1>Templates</h1>
        <p className="mt-1 text-sm">Reusable notes, projects, and tasks.</p>
      </div>
      <Card>
        <form className="space-y-3" onSubmit={onCreate}>
          <div className="space-y-1">
            <Label htmlFor="template-name">Name</Label>
            <Input id="template-name" value={name} onChange={(event) => setName(event.target.value)} required />
          </div>
          <div className="space-y-1">
            <Label htmlFor="template-kind">Kind</Label>
            <select id="template-kind" className="w-full" value={kind} onChange={(event) => setKind(event.target.value)}>
              <option value="note">Note</option>
              <option value="project">Project</option>
              <option value="task">Task</option>
            </select>
          </div>
          <div className="space-y-1">
            <Label htmlFor="template-content">Content</Label>
            <Textarea id="template-content" value={content} onChange={(event) => setContent(event.target.value)} />
          </div>
          <Button type="submit">Save template</Button>
        </form>
      </Card>
      {templates.map((template) => (
        <Card key={template.id} className="flex items-center justify-between gap-3">
          <div>
            <p className="font-medium">{template.name}</p>
            <p className="text-xs text-muted">{template.kind}</p>
          </div>
          <div className="flex gap-2">
            <Button size="sm" onClick={() => void applyTemplate(template)}>
              Use
            </Button>
            <Button size="sm" variant="ghost" onClick={() => void api.deleteTemplate(template.id).then(load)}>
              Delete
            </Button>
          </div>
        </Card>
      ))}
    </div>
  )
}
