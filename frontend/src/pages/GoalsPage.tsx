import { useEffect, useState, type FormEvent } from 'react'
import { api, type Goal } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { ConfirmDialog } from '@/components/ConfirmDialog'

export function GoalsPage() {
  const [goals, setGoals] = useState<Goal[]>([])
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [target, setTarget] = useState('')
  const [milestone, setMilestone] = useState<Record<string, string>>({})
  const [pendingDelete, setPendingDelete] = useState<Goal | null>(null)

  async function load() {
    setGoals(await api.listGoals())
  }

  useEffect(() => {
    void load()
  }, [])

  async function onCreate(event: FormEvent) {
    event.preventDefault()
    await api.createGoal({ title, description: description || null, target_date: target || null })
    setTitle('')
    setDescription('')
    setTarget('')
    await load()
  }

  return (
    <div className="space-y-6">
      <div>
        <h1>Goals</h1>
        <p className="mt-1 text-sm">Long-term objectives and the milestones that move them forward.</p>
      </div>
      <Card>
        <form className="space-y-3" onSubmit={onCreate}>
          <div className="space-y-1">
            <Label htmlFor="goal-title">Title</Label>
            <Input id="goal-title" value={title} onChange={(event) => setTitle(event.target.value)} required />
          </div>
          <div className="space-y-1">
            <Label htmlFor="goal-description">Why this matters</Label>
            <Textarea id="goal-description" value={description} onChange={(event) => setDescription(event.target.value)} />
          </div>
          <div className="space-y-1">
            <Label htmlFor="goal-target">Target date</Label>
            <Input id="goal-target" type="date" value={target} onChange={(event) => setTarget(event.target.value)} />
          </div>
          <Button type="submit">Create goal</Button>
        </form>
      </Card>
      {goals.map((goal) => (
        <Card key={goal.id} className="space-y-3">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2>{goal.title}</h2>
              <p className="text-xs text-muted">
                {goal.status}
                {goal.target_date ? `, ${goal.target_date}` : ''}
              </p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" onClick={() => void api.updateGoal(goal.id, { status: goal.status === 'completed' ? 'active' : 'completed' }).then(load)}>
                {goal.status === 'completed' ? 'Reopen' : 'Complete'}
              </Button>
              <Button size="sm" variant="ghost" onClick={() => setPendingDelete(goal)}>
                Delete
              </Button>
            </div>
          </div>
          {goal.description ? <p className="text-sm">{goal.description}</p> : null}
          <ul className="space-y-2 text-sm">
            {goal.milestones.map((item) => (
              <li key={item.id}>
                <label className="flex items-center gap-2">
                  <input type="checkbox" checked={item.is_done} onChange={(event) => void api.updateMilestone(item.id, event.target.checked).then(load)} />
                  {item.title}
                </label>
              </li>
            ))}
          </ul>
          <form
            className="flex gap-2"
            onSubmit={(event) => {
              event.preventDefault()
              const value = milestone[goal.id]?.trim()
              if (!value) return
              void api.addMilestone(goal.id, value).then(() => {
                setMilestone((current) => ({ ...current, [goal.id]: '' }))
                return load()
              })
            }}
          >
            <Input value={milestone[goal.id] ?? ''} onChange={(event) => setMilestone((current) => ({ ...current, [goal.id]: event.target.value }))} placeholder="Milestone" />
            <Button type="submit" size="sm">
              Add
            </Button>
          </form>
        </Card>
      ))}
      {pendingDelete ? (
        <ConfirmDialog
          title="Delete goal"
          body={`Delete “${pendingDelete.title}” and its milestones?`}
          onCancel={() => setPendingDelete(null)}
          onConfirm={() => {
            void api.deleteGoal(pendingDelete.id).then(() => {
              setPendingDelete(null)
              return load()
            })
          }}
        />
      ) : null}
    </div>
  )
}
