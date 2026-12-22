import { useEffect, useState, type ReactNode } from 'react'
import { api, type ArchiveData } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'

export function ArchivePage() {
  const [data, setData] = useState<ArchiveData | null>(null)
  const [offset, setOffset] = useState(0)

  async function load(nextOffset = offset) {
    setData(await api.archive(nextOffset))
    setOffset(nextOffset)
  }

  useEffect(() => {
    void load()
  }, [])

  if (!data) return <p className="text-sm text-muted">Loading archive…</p>

  return (
    <div className="space-y-6">
      <div>
        <h1>Archive</h1>
        <p className="mt-1 text-sm">Restore items or delete them permanently.</p>
      </div>
      <Section title="Tasks">
        {data.tasks.map((task) => (
          <Row
            key={task.id}
            title={task.title}
            onRestore={() => api.restoreTask(task.id).then(() => load())}
            onDelete={() => api.deleteTask(task.id).then(() => load())}
          />
        ))}
      </Section>
      <Section title="Knowledge">
        {data.knowledge.map((item) => (
          <Row
            key={item.id}
            title={item.title}
            onRestore={() => api.restoreKnowledge(item.id).then(() => load())}
            onDelete={() => api.deleteKnowledge(item.id).then(() => load())}
          />
        ))}
      </Section>
      <Section title="Projects">
        {data.projects.map((project) => (
          <Row
            key={project.id}
            title={project.name}
            onRestore={() => api.restoreProject(project.id).then(() => load())}
            onDelete={() => api.deleteProject(project.id).then(() => load())}
          />
        ))}
      </Section>
      <div className="flex gap-2">
        <Button variant="outline" disabled={offset === 0} onClick={() => void load(Math.max(0, offset - (data.limit ?? 50)))}>
          Previous
        </Button>
        <Button variant="outline" disabled={data.next_offset == null} onClick={() => void load(data.next_offset ?? offset)}>
          Next
        </Button>
      </div>
    </div>
  )
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card>
      <h2>{title}</h2>
      <div className="mt-3 space-y-2">{children}</div>
    </Card>
  )
}

function Row({ title, onRestore, onDelete }: { title: string; onRestore: () => Promise<unknown>; onDelete: () => Promise<unknown> }) {
  return (
    <div className="flex items-center justify-between gap-3 text-sm">
      <span>{title}</span>
      <div className="flex gap-2">
        <Button size="sm" variant="outline" onClick={() => void onRestore()}>
          Restore
        </Button>
        <Button size="sm" variant="ghost" onClick={() => void onDelete()}>
          Delete
        </Button>
      </div>
    </div>
  )
}
