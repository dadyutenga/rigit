import { useEffect, useState } from 'react'
import { api } from '@/lib/api'
import { todayISO } from '@/lib/dates'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'

export function JournalPage() {
  const [date, setDate] = useState(todayISO())
  const [content, setContent] = useState('')
  const [saved, setSaved] = useState('')

  useEffect(() => {
    void api.getJournal(date).then((entry) => setContent(entry.content ?? ''))
  }, [date])

  async function save() {
    await api.saveJournal(date, content)
    setSaved('Saved')
  }

  return (
    <div className="space-y-4">
      <div>
        <h1>Journal</h1>
        <p className="mt-1 text-sm">A daily place for thoughts and reflections.</p>
      </div>
      <Card className="space-y-3">
        <div className="space-y-1">
          <Label htmlFor="journal-date">Date</Label>
          <Input id="journal-date" type="date" value={date} onChange={(event) => setDate(event.target.value)} />
        </div>
        <div className="space-y-1">
          <Label htmlFor="journal-entry">Entry</Label>
          <Textarea id="journal-entry" className="min-h-72" value={content} onChange={(event) => setContent(event.target.value)} />
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => void save()}>Save entry</Button>
          {saved ? <span className="text-sm text-muted">{saved}</span> : null}
        </div>
      </Card>
    </div>
  )
}
