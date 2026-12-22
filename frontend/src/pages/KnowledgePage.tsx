import { useEffect, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api, type Folder, type KnowledgeItem, type VoiceClip } from '@/lib/api'
import { Chip } from '@/components/stripe/views'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { LoadingState } from '@/components/LoadingState'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { VoiceRecorder } from '@/components/VoiceRecorder'
import { VoiceNotePlayer } from '@/components/VoiceNotePlayer'

const types = ['all', 'note', 'inspiration', 'bookmark', 'quote', 'person', 'book', 'paper', 'website', 'video', 'article', 'product', 'technology', 'idea'] as const

export function KnowledgePage() {
  const [params, setParams] = useSearchParams()
  const type = params.get('type') ?? 'all'
  const [items, setItems] = useState<KnowledgeItem[]>([])
  const [folders, setFolders] = useState<Folder[]>([])
  const [folderName, setFolderName] = useState('')
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [pendingDelete, setPendingDelete] = useState<KnowledgeItem | null>(null)
  const [pendingClip, setPendingClip] = useState<{ noteId: string; clip: VoiceClip } | null>(null)
  const [clipError, setClipError] = useState<{ noteId: string; message: string } | null>(null)
  const [listError, setListError] = useState('')
  const folderId = params.get('folder_id') ?? ''
  const pageSize = 40

  async function load(offset = 0) {
    if (offset === 0) setLoading(true)
    try {
    const [nextItems, nextFolders] = await Promise.all([
      api.listKnowledge({
        type: type === 'all' ? undefined : type,
        folder_id: folderId || undefined,
        summary: 'true',
        limit: String(pageSize),
        offset: String(offset),
      }),
      offset === 0 ? api.listFolders('notes') : Promise.resolve(folders),
    ])
    setItems((current) => (offset === 0 ? nextItems : [...current, ...nextItems]))
    setHasMore(nextItems.length === pageSize)
    if (offset === 0) setFolders(nextFolders)
    } finally {
      if (offset === 0) setLoading(false)
    }
  }

  useEffect(() => {
    void load(0)
  }, [type, folderId])

  async function onCreateFolder(event: FormEvent) {
    event.preventDefault()
    if (!folderName.trim()) return
    await api.createFolder({ name: folderName.trim(), scope: 'notes' })
    setFolderName('')
    await load()
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1>Notes</h1>
          <p className="mt-1 text-sm text-muted">Notes, quotes, bookmarks, and other things you kept.</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <VoiceRecorder
            onSend={async (file, durationSeconds) => {
              await api.createVoiceNote(file, { duration_seconds: durationSeconds })
              try {
                await load(0)
              } catch (err) {
                setListError(err instanceof Error ? err.message : 'Could not refresh notes')
              }
            }}
          />
          <Link to="/knowledge/new">
            <Button>New note</Button>
          </Link>
        </div>
      </div>
      {listError ? (
        <p className="text-sm text-pretty text-danger" role="alert">
          {listError}
        </p>
      ) : null}
      <div className="flex flex-wrap gap-2">
        {types.map((item) => (
          <Chip key={item} selected={type === item} onClick={() => setParams(item === 'all' ? {} : { type: item })}>
            {item.charAt(0).toUpperCase() + item.slice(1)}
          </Chip>
        ))}
      </div>
      <div className="flex flex-wrap gap-2">
        <Button size="sm" variant={folderId ? 'outline' : 'selected'} onClick={() => setParams(type === 'all' ? {} : { type })}>
          All folders
        </Button>
        {folders.map((folder) => (
          <Button key={folder.id} size="sm" variant={folderId === folder.id ? 'selected' : 'outline'} onClick={() => setParams({ ...(type === 'all' ? {} : { type }), folder_id: folder.id })}>
            {folder.name}
          </Button>
        ))}
      </div>
      <form className="flex gap-2" onSubmit={onCreateFolder}>
        <div className="min-w-56 flex-1 space-y-1">
          <Label htmlFor="notes-folder">Folder name</Label>
          <Input id="notes-folder" value={folderName} onChange={(event) => setFolderName(event.target.value)} />
        </div>
        <Button type="submit" variant="outline">
          Add folder
        </Button>
      </form>
      {loading ? <LoadingState label="Loading notes…" /> : null}
      {!loading && items.length === 0 ? <p className="text-muted">No notes yet. Write one to keep it here.</p> : null}
      <div className="grid gap-3">
        {items.map((item) => (
          <Card key={item.id}>
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0 flex-1">
                <Link to={`/knowledge/${item.id}`} className="font-medium">
                  {item.title}
                </Link>
                {(item.voice_notes ?? []).map((clip) => (
                  <div key={clip.id} className="mt-2">
                    <VoiceNotePlayer clip={clip} onDelete={() => setPendingClip({ noteId: item.id, clip })} />
                  </div>
                ))}
                {clipError?.noteId === item.id ? (
                  <p className="mt-1 text-sm text-pretty text-danger" role="alert">
                    {clipError.message}
                  </p>
                ) : null}
                {item.is_pinned ? <p className="mt-1 text-xs text-muted">Pinned</p> : null}
                <p className="mt-1 text-xs text-muted">{item.type}</p>
                {item.source_url ? (
                  <a className="mt-2 block text-sm" href={item.source_url} target="_blank" rel="noreferrer">
                    {item.source_url}
                  </a>
                ) : null}
              </div>
              <div className="flex gap-2">
                <Button size="sm" variant="ghost" onClick={() => void api.archiveKnowledge(item.id).then(() => load(0))}>
                  Archive
                </Button>
                <Button size="sm" variant="ghost" onClick={() => setPendingDelete(item)}>
                  Delete
                </Button>
              </div>
            </div>
          </Card>
        ))}
      </div>
      {pendingClip ? (
        <ConfirmDialog
          title="Delete this recording?"
          body="The voice note will be removed from this note."
          onConfirm={() => {
            const { noteId, clip } = pendingClip
            void api
              .deleteVoiceNote(noteId, clip.id)
              .then(async () => {
                setPendingClip(null)
                setClipError(null)
                try {
                  await load(0)
                } catch (err) {
                  setClipError({ noteId, message: err instanceof Error ? err.message : 'Could not refresh notes' })
                }
              })
              .catch((err) => {
                setPendingClip(null)
                setClipError({ noteId, message: err instanceof Error ? err.message : 'Could not delete the recording' })
              })
          }}
          onCancel={() => setPendingClip(null)}
        />
      ) : null}
      {pendingDelete ? (
        <ConfirmDialog
          title={`Delete ${pendingDelete.title}?`}
          body="The note will move to Archive. You can restore it or delete it forever from there."
          onConfirm={() =>
            void api.archiveKnowledge(pendingDelete.id).then(() => {
              setPendingDelete(null)
              return load(0)
            })
          }
          onCancel={() => setPendingDelete(null)}
        />
      ) : null}
      {hasMore ? (
        <Button variant="outline" onClick={() => void load(items.length)}>
          Load more
        </Button>
      ) : null}
    </div>
  )
}
