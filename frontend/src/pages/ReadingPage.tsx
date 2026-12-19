import { useEffect, useState, type FormEvent } from 'react'
import { api, type ReadingItem } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function ReadingPage() {
  const [items, setItems] = useState<ReadingItem[]>([])
  const [kind, setKind] = useState('article')
  const [title, setTitle] = useState('')
  const [author, setAuthor] = useState('')
  const [url, setUrl] = useState('')

  async function load() {
    setItems(await api.listReading())
  }

  useEffect(() => {
    void load()
  }, [])

  async function onCreate(event: FormEvent) {
    event.preventDefault()
    await api.createReading({ kind, title, author: author || null, source_url: url || null })
    setTitle('')
    setAuthor('')
    setUrl('')
    await load()
  }

  return (
    <div className="space-y-6">
      <div>
        <h1>Reading list</h1>
        <p className="mt-1 text-sm">Articles, books, and papers you want to finish.</p>
      </div>
      <Card>
        <form className="grid gap-3 md:grid-cols-2" onSubmit={onCreate}>
          <div className="space-y-1">
            <Label htmlFor="reading-title">Title</Label>
            <Input id="reading-title" value={title} onChange={(event) => setTitle(event.target.value)} required />
          </div>
          <div className="space-y-1">
            <Label htmlFor="reading-kind">Kind</Label>
            <select id="reading-kind" className="w-full" value={kind} onChange={(event) => setKind(event.target.value)}>
              <option value="article">Article</option>
              <option value="book">Book</option>
              <option value="paper">Paper</option>
            </select>
          </div>
          <div className="space-y-1">
            <Label htmlFor="reading-author">Author</Label>
            <Input id="reading-author" value={author} onChange={(event) => setAuthor(event.target.value)} />
          </div>
          <div className="space-y-1">
            <Label htmlFor="reading-url">Source URL</Label>
            <Input id="reading-url" value={url} onChange={(event) => setUrl(event.target.value)} />
          </div>
          <Button type="submit" className="w-fit">Add item</Button>
        </form>
      </Card>
      <div className="space-y-3">
        {items.map((item) => (
          <Card key={item.id} className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
            <div>
              <p className="font-medium">{item.title}</p>
              <p className="text-xs text-muted">
                {item.kind}, {item.status}
                {item.author ? `, ${item.author}` : ''}
              </p>
            </div>
            <div className="flex gap-2">
              <select
                value={item.status}
                onChange={(event) => void api.updateReading(item.id, { status: event.target.value }).then(load)}
              >
                <option value="queued">Queued</option>
                <option value="reading">Reading</option>
                <option value="finished">Finished</option>
              </select>
              <Button size="sm" variant="ghost" onClick={() => void api.deleteReading(item.id).then(load)}>
                Remove
              </Button>
            </div>
          </Card>
        ))}
      </div>
    </div>
  )
}
