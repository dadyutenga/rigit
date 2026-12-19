import { useEffect, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api, type Folder, type KnowledgeItem } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

const types = ['all', 'note', 'inspiration', 'bookmark', 'quote', 'person', 'book', 'paper', 'website', 'video', 'article', 'product', 'technology', 'idea'] as const

export function KnowledgePage() {
  const [params, setParams] = useSearchParams()
  const type = params.get('type') ?? 'all'
  const [items, setItems] = useState<KnowledgeItem[]>([])
  const [folders, setFolders] = useState<Folder[]>([])
  const [folderName, setFolderName] = useState('')
  const folderId = params.get('folder_id') ?? ''

  async function load() {
    const [nextItems, nextFolders] = await Promise.all([
      api.listKnowledge(type === 'all' ? {} : { type }),
      api.listFolders('notes'),
    ])
    setItems(folderId ? nextItems.filter((item) => item.folder_id === folderId) : nextItems)
    setFolders(nextFolders)
  }

  useEffect(() => {
    void load()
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
        <Link to="/knowledge/new">
          <Button>New note</Button>
        </Link>
      </div>
      <div className="flex flex-wrap gap-2">
        {types.map((item) => (
          <Button key={item} size="sm" variant={type === item ? 'selected' : 'outline'} onClick={() => setParams(item === 'all' ? {} : { type: item })}>
            {item.charAt(0).toUpperCase() + item.slice(1)}
          </Button>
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
      <div className="grid gap-3">
        {items.map((item) => (
          <Card key={item.id}>
            <div className="flex items-start justify-between gap-3">
              <div>
                <Link to={`/knowledge/${item.id}`} className="font-medium">
                  {item.title}
                </Link>
                {item.is_pinned ? <p className="mt-1 text-xs text-muted">Pinned</p> : null}
                <p className="mt-1 text-xs text-muted">{item.type}</p>
                {item.source_url ? (
                  <a className="mt-2 block text-sm" href={item.source_url} target="_blank" rel="noreferrer">
                    {item.source_url}
                  </a>
                ) : null}
              </div>
              <Button size="sm" variant="ghost" onClick={() => void api.archiveKnowledge(item.id).then(load)}>
                Archive
              </Button>
            </div>
          </Card>
        ))}
      </div>
    </div>
  )
}
