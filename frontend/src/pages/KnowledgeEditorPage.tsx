import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, type Folder, type KnowledgeItem, type KnowledgeType, type KnowledgeVersion, type LinkedNote, type LibraryFile, type Project, type Tag, type VoiceClip } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { MarkdownView } from '@/components/MarkdownView'
import { TagPicker } from '@/components/TagPicker'
import { Label } from '@/components/ui/label'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { LoadingState } from '@/components/LoadingState'
import { VoiceRecorder } from '@/components/VoiceRecorder'
import { VoiceNotePlayer } from '@/components/VoiceNotePlayer'

const types: KnowledgeType[] = ['note', 'inspiration', 'bookmark', 'quote', 'person', 'book', 'paper', 'website', 'video', 'article', 'product', 'technology', 'idea']

export function KnowledgeEditorPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const isNew = !id || id === 'new'
  const [item, setItem] = useState<Partial<KnowledgeItem>>({ type: 'note', title: '', content: '', is_pinned: false })
  const [projects, setProjects] = useState<Project[]>([])
  const [folders, setFolders] = useState<Folder[]>([])
  const [files, setFiles] = useState<LibraryFile[]>([])
  const [tags, setTags] = useState<Tag[]>([])
  const [tagIds, setTagIds] = useState<string[]>([])
  const [preview, setPreview] = useState(false)
  const [versions, setVersions] = useState<KnowledgeVersion[]>([])
  const [links, setLinks] = useState<{ outgoing: LinkedNote[]; backlinks: LinkedNote[]; related: LinkedNote[] }>({ outgoing: [], backlinks: [], related: [] })
  const [status, setStatus] = useState('')
  const [loading, setLoading] = useState(!isNew)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [pendingVoice, setPendingVoice] = useState<VoiceClip | null>(null)
  const saveTimer = useRef<number | null>(null)
  const voiceUploadRef = useRef(false)
  const draftKey = `rigit-draft-${id ?? 'new'}`

  useEffect(() => {
    setLoading(!isNew)
    void Promise.all([api.listProjects(), api.listTags(), api.listFolders('notes'), api.listFiles()]).then(([nextProjects, nextTags, nextFolders, nextFiles]) => {
      setProjects(nextProjects)
      setTags(nextTags)
      setFolders(nextFolders)
      setFiles(nextFiles)
    })
    if (!isNew && id) {
      void api.getKnowledge(id).then((next) => {
        const draft = localStorage.getItem(draftKey)
        setItem(draft ? { ...next, content: draft } : next)
        setTagIds(next.tags.map((tag) => tag.id))
        if (draft) setStatus('Recovered an unsaved draft')
        setLoading(false)
      }).catch(() => setLoading(false))
      void api.knowledgeVersions(id).then(setVersions)
      void api.knowledgeLinks(id).then(setLinks)
    } else {
      const draft = localStorage.getItem(draftKey)
      if (draft) {
        setItem((current) => ({ ...current, content: draft }))
        setStatus('Recovered an unsaved draft')
      }
    }
  }, [id, isNew, draftKey])

  useEffect(() => {
    localStorage.setItem(draftKey, item.content ?? '')
    if (isNew || !id || !item.title) return
    if (saveTimer.current) window.clearTimeout(saveTimer.current)
    const attempt = () => {
      if (voiceUploadRef.current) {
        saveTimer.current = window.setTimeout(attempt, 900)
        return
      }
      void api
        .updateKnowledge(id, {
          type: item.type,
          title: item.title,
          content: item.content,
          source_url: item.source_url,
          project_id: item.project_id,
          folder_id: item.folder_id,
          category: item.category,
          is_pinned: item.is_pinned,
          is_favorite: item.is_favorite,
          tag_ids: tagIds,
        })
        .then((saved) => {
          setItem((current) => ({
            ...saved,
            voice_notes: saved.voice_notes ?? current.voice_notes,
          }))
          setStatus('Autosaved')
          localStorage.removeItem(draftKey)
        })
        .catch(() => setStatus('Autosave failed'))
    }
    saveTimer.current = window.setTimeout(attempt, 900)
    return () => {
      if (saveTimer.current) window.clearTimeout(saveTimer.current)
    }
  }, [item.title, item.content, item.type, item.source_url, item.project_id, item.folder_id, item.category, item.is_pinned, item.is_favorite, tagIds, id, isNew, draftKey])

  async function onSave(event: FormEvent) {
    event.preventDefault()
    const body = {
      type: item.type,
      title: item.title,
      content: item.content,
      source_url: item.source_url,
      project_id: item.project_id,
      folder_id: item.folder_id,
      category: item.category,
      is_pinned: item.is_pinned,
      is_favorite: item.is_favorite,
      tag_ids: tagIds,
    }
    const saved = isNew ? await api.createKnowledge(body) : await api.updateKnowledge(id!, body)
    localStorage.removeItem(draftKey)
    navigate(`/knowledge/${saved.id}`)
    setItem((current) => ({
      ...saved,
      voice_notes: saved.voice_notes ?? current.voice_notes,
    }))
  }

  async function onSendVoice(file: File, durationSeconds: number) {
    voiceUploadRef.current = true
    try {
      if (!isNew && id) {
        const clip = await api.attachVoiceNote(id, file, durationSeconds)
        setItem((current) => {
          const notes = current.voice_notes ?? []
          if (notes.some((entry) => entry.id === clip.id)) return current
          return { ...current, voice_notes: [...notes, clip] }
        })
        return
      }
      const saved = await api.createVoiceNote(file, {
        duration_seconds: durationSeconds,
        title: item.title ?? '',
        content: item.content ?? '',
        folder_id: item.folder_id,
        project_id: item.project_id,
      })
      localStorage.removeItem(draftKey)
      navigate(`/knowledge/${saved.id}`)
    } finally {
      voiceUploadRef.current = false
    }
  }

  async function attachFile(fileId: string) {
    if (!id || isNew) return
    await api.linkFile(fileId, { knowledge_id: id })
    const file = files.find((entry) => entry.id === fileId)
    if (file?.kind === 'image') {
      setItem((current) => ({ ...current, content: `${current.content ?? ''}\n\n![${file.name}](/api/v1/files/${file.id}/preview)\n` }))
    } else if (file) {
      setItem((current) => ({ ...current, content: `${current.content ?? ''}\n\n[${file.name}](/api/v1/files/${file.id}/download)\n` }))
    }
  }

  const words = (item.content ?? '').trim() ? (item.content ?? '').trim().split(/\s+/).length : 0

  if (loading) return <LoadingState label="Loading note…" />

  return (
    <div className="space-y-4">
      <Link to="/knowledge" className="text-sm text-muted">
        Back to knowledge
      </Link>
      <Card>
        <form className="space-y-3" onSubmit={onSave}>
          <div className="space-y-1">
            <Label htmlFor="note-title">Title</Label>
            <Input id="note-title" value={item.title ?? ''} onChange={(event) => setItem({ ...item, title: event.target.value })} required />
          </div>
          <div className="grid gap-3 md:grid-cols-2">
            <select className="w-full" value={item.type} onChange={(event) => setItem({ ...item, type: event.target.value as KnowledgeType })}>
              {types.map((type) => (
                <option key={type} value={type}>
                  {type}
                </option>
              ))}
            </select>
            <select className="w-full" value={item.project_id ?? ''} onChange={(event) => setItem({ ...item, project_id: event.target.value || null })}>
              <option value="">No project</option>
              {projects.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
            <select className="w-full" value={item.folder_id ?? ''} onChange={(event) => setItem({ ...item, folder_id: event.target.value || null })}>
              <option value="">No folder</option>
              {folders.map((folder) => (
                <option key={folder.id} value={folder.id}>
                  {folder.name}
                </option>
              ))}
            </select>
            <Input value={item.category ?? ''} onChange={(event) => setItem({ ...item, category: event.target.value })} placeholder="Category" />
          </div>
          <Input value={item.source_url ?? ''} onChange={(event) => setItem({ ...item, source_url: event.target.value })} placeholder="Source URL" />
          <div className="flex flex-wrap gap-2">
            <Button type="button" size="sm" variant={preview ? 'outline' : 'selected'} onClick={() => setPreview(false)}>
              Write
            </Button>
            <Button type="button" size="sm" variant={preview ? 'selected' : 'outline'} onClick={() => setPreview(true)}>
              Preview
            </Button>
            <label className="ml-auto flex items-center gap-2 text-sm">
              <input type="checkbox" checked={Boolean(item.is_pinned)} onChange={(event) => setItem({ ...item, is_pinned: event.target.checked })} />
              Pin
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={Boolean(item.is_favorite)} onChange={(event) => setItem({ ...item, is_favorite: event.target.checked })} />
              Favorite
            </label>
          </div>
          {preview ? <MarkdownView content={item.content} /> : <Textarea className="min-h-64" value={item.content ?? ''} onChange={(event) => setItem({ ...item, content: event.target.value })} placeholder="Write Markdown. Link notes with [[Note title]]." />}
          <p className="text-xs text-muted">
            {words} words, {Math.max(1, Math.round(words / 200) || 0)} min read
            {status ? `, ${status}` : ''}
          </p>
          <VoiceRecorder onSend={onSendVoice} />
          {(item.voice_notes ?? []).map((clip) => (
            <VoiceNotePlayer key={clip.id} clip={clip} onDelete={isNew || !id ? undefined : () => setPendingVoice(clip)} />
          ))}
          {!isNew ? (
            <select className="w-full" defaultValue="" onChange={(event) => event.target.value && void attachFile(event.target.value)}>
              <option value="">Attach a library file</option>
              {files.map((file) => (
                <option key={file.id} value={file.id}>
                  {file.name}
                </option>
              ))}
            </select>
          ) : null}
          <TagPicker tags={tags} selected={tagIds} onChange={setTagIds} onCreated={(tag) => setTags((current) => [...current, tag])} />
          <div className="flex gap-2">
            <Button type="submit">Save</Button>
            {!isNew && id ? (
              <>
                <Button type="button" variant="outline" onClick={() => void api.archiveKnowledge(id).then(() => navigate('/knowledge'))}>
                  Archive
                </Button>
                <Button type="button" variant="ghost" onClick={() => setConfirmDelete(true)}>
                  Delete
                </Button>
              </>
            ) : null}
          </div>
        </form>
      </Card>
      {!isNew ? (
        <div className="grid gap-4 lg:grid-cols-3">
          <Card>
            <h2>Backlinks</h2>
            <ul className="mt-2 space-y-1 text-sm">
              {links.backlinks.length === 0 ? <li className="text-muted">No backlinks yet.</li> : null}
              {links.backlinks.map((note) => (
                <li key={note.id}>
                  <Link className="hover:underline" to={`/knowledge/${note.id}`}>
                    {note.title}
                  </Link>
                </li>
              ))}
            </ul>
          </Card>
          <Card>
            <h2>Related</h2>
            <ul className="mt-2 space-y-1 text-sm">
              {links.related.length === 0 ? <li className="text-muted">No related notes yet.</li> : null}
              {links.related.map((note) => (
                <li key={note.id}>
                  <Link className="hover:underline" to={`/knowledge/${note.id}`}>
                    {note.title}
                  </Link>
                </li>
              ))}
            </ul>
          </Card>
          <Card>
            <h2>History</h2>
            <ul className="mt-2 space-y-2 text-sm">
              {versions.map((version) => (
                <li key={version.id} className="flex items-center justify-between gap-2">
                  <span>{new Date(version.created_at).toLocaleString()}</span>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() =>
                      void api.restoreKnowledgeVersion(id!, version.id).then((saved) => {
                        setItem((current) => ({
                          ...saved,
                          voice_notes: saved.voice_notes ?? current.voice_notes,
                        }))
                        return api.knowledgeVersions(id!).then(setVersions)
                      })
                    }
                  >
                    Restore
                  </Button>
                </li>
              ))}
            </ul>
          </Card>
        </div>
      ) : null}
      {pendingVoice && id && !isNew ? (
        <ConfirmDialog
          title="Delete this recording?"
          body="The voice note will be removed from this note."
          onConfirm={() => {
            const clipId = pendingVoice.id
            void api
              .deleteVoiceNote(id, clipId)
              .then(() => {
                setItem((current) => ({
                  ...current,
                  voice_notes: (current.voice_notes ?? []).filter((clip) => clip.id !== clipId),
                }))
                setPendingVoice(null)
              })
              .catch((err) => {
                setPendingVoice(null)
                setStatus(err instanceof Error ? err.message : 'Could not delete the recording')
              })
          }}
          onCancel={() => setPendingVoice(null)}
        />
      ) : null}
      {confirmDelete && id ? (
        <ConfirmDialog
          title={`Delete ${item.title || 'this note'}?`}
          body="The note will move to Archive. You can restore it or delete it forever from there."
          onConfirm={() => void api.archiveKnowledge(id).then(() => navigate('/knowledge'))}
          onCancel={() => setConfirmDelete(false)}
        />
      ) : null}
    </div>
  )
}
