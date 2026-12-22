import { useState, type FormEvent } from 'react'
import { api } from '@/lib/api'
import { todayISO } from '@/lib/dates'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'

type CaptureType = 'task' | 'note' | 'inspiration' | 'bookmark' | 'journal' | 'quote' | 'idea'

export function QuickCapture({
  onCreated,
  open: openProp,
  onOpenChange,
}: {
  onCreated?: () => void
  open?: boolean
  onOpenChange?: (open: boolean) => void
}) {
  const [uncontrolledOpen, setUncontrolledOpen] = useState(false)
  const open = openProp ?? uncontrolledOpen
  function setOpen(next: boolean) {
    onOpenChange?.(next)
    if (openProp === undefined) setUncontrolledOpen(next)
  }
  const [type, setType] = useState<CaptureType>('task')
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [url, setUrl] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function onSubmit(event: FormEvent) {
    event.preventDefault()
    setPending(true)
    setError('')
    try {
      if (type === 'task') {
        await api.createTask({ title, description: content || null })
      } else if (type === 'journal') {
        const today = todayISO()
        const existing = await api.getJournal(today)
        await api.saveJournal(today, [existing.content, title, content].filter(Boolean).join('\n\n'))
      } else {
        await api.createKnowledge({
          type,
          title,
          content: content || null,
          source_url: url || null,
        })
      }
      setTitle('')
      setContent('')
      setUrl('')
      setOpen(false)
      onCreated?.()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not keep this. Check the title and try again.')
    } finally {
      setPending(false)
    }
  }

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="fixed right-4 bottom-20 z-20 bg-accent px-3 py-2 text-sm font-semibold text-accent-foreground md:hidden"
      >
        Write
      </button>
      {open ? (
        <div className="fixed inset-0 z-30 flex items-end justify-center bg-[#1c2824cc] p-4 md:items-center">
          <form onSubmit={onSubmit} className="w-full max-w-xl bg-card p-6">
            <div className="mb-4 flex items-baseline justify-between gap-4">
              <h2>Write it down</h2>
              <Button type="button" variant="ghost" size="sm" onClick={() => setOpen(false)}>
                Close
              </Button>
            </div>
            <div className="mb-4 flex flex-wrap gap-3">
              {(['task', 'note', 'inspiration', 'bookmark', 'journal', 'quote', 'idea'] as CaptureType[]).map((item) => (
                <button key={item} type="button" className={type === item ? 'tag tag-selected' : 'tag'} onClick={() => setType(item)}>
                  {item.charAt(0).toUpperCase() + item.slice(1)}
                </button>
              ))}
            </div>
            <div className="space-y-4">
              <div className="space-y-1">
                <Label htmlFor="capture-title">Title</Label>
                <Input id="capture-title" value={title} onChange={(event) => setTitle(event.target.value)} required />
              </div>
              {type === 'bookmark' ? (
                <div className="space-y-1">
                  <Label htmlFor="capture-url">Source</Label>
                  <Input id="capture-url" value={url} onChange={(event) => setUrl(event.target.value)} />
                </div>
              ) : null}
              <div className="space-y-1">
                <Label htmlFor="capture-content">Details</Label>
                <Textarea id="capture-content" value={content} onChange={(event) => setContent(event.target.value)} />
              </div>
              {error ? <p className="text-sm text-danger">{error}</p> : null}
              <Button disabled={pending}>{pending ? 'Keeping…' : 'Keep'}</Button>
            </div>
          </form>
        </div>
      ) : null}
    </>
  )
}
