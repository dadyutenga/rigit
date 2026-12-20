import { useEffect, useMemo, useState, type DragEvent, type FormEvent } from 'react'
import { api, type Folder, type LibraryFile, type Project, type Tag } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { TagPicker } from '@/components/TagPicker'
import { Label } from '@/components/ui/label'

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

export function LibraryPage({ mediaOnly = false }: { mediaOnly?: boolean }) {
  const [folders, setFolders] = useState<Folder[]>([])
  const [files, setFiles] = useState<LibraryFile[]>([])
  const [projects, setProjects] = useState<Project[]>([])
  const [tags, setTags] = useState<Tag[]>([])
  const [folderId, setFolderId] = useState('')
  const [query, setQuery] = useState('')
  const [folderName, setFolderName] = useState('')
  const [selected, setSelected] = useState<LibraryFile | null>(null)
  const [text, setText] = useState('')
  const [snippets, setSnippets] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  const [dragging, setDragging] = useState(false)

  const visibleFolders = useMemo(
    () => folders.filter((folder) => (folderId ? folder.parent_id === folderId : !folder.parent_id)),
    [folders, folderId],
  )

  async function load() {
    const [nextFolders, nextFiles, nextProjects, nextTags] = await Promise.all([
      api.listFolders('files'),
      api.listFiles({
        folder_id: folderId || undefined,
        q: query || undefined,
        kind: mediaOnly ? 'image' : undefined,
      }),
      api.listProjects(),
      api.listTags(),
    ])
    setFolders(nextFolders)
    setFiles(nextFiles)
    setProjects(nextProjects)
    setTags(nextTags)
  }

  useEffect(() => {
    void load().catch((err) => setError(err instanceof Error ? err.message : 'Could not load library'))
  }, [folderId, query, mediaOnly])

  useEffect(() => {
    const readable = files.filter((file) => file.kind === 'markdown' || file.kind === 'code' || file.kind === 'document' || file.kind === 'spreadsheet')
    if (readable.length === 0) return
    let cancelled = false
    void Promise.all(
      readable.map(async (file) => {
        try {
          const payload = await api.fileText(file.id)
          return [file.id, (payload.content ?? '').slice(0, 900)] as const
        } catch {
          return [file.id, ''] as const
        }
      }),
    ).then((entries) => {
      if (!cancelled) setSnippets(Object.fromEntries(entries))
    })
    return () => {
      cancelled = true
    }
  }, [files])

  async function upload(list: FileList | File[]) {
    const filesToUpload = Array.from(list)
    if (filesToUpload.length === 0) return
    try {
      setError('')
      await api.uploadFiles(filesToUpload, { folder_id: folderId })
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not upload files')
    }
  }

  async function onCreateFolder(event: FormEvent) {
    event.preventDefault()
    if (!folderName.trim()) return
    await api.createFolder({ name: folderName.trim(), parent_id: folderId || null, scope: 'files' })
    setFolderName('')
    await load()
  }

  async function openFile(file: LibraryFile) {
    setSelected(file)
    setText('')
    if (file.kind === 'markdown' || file.kind === 'code' || file.extension === 'txt' || file.extension === 'csv' || file.extension === 'json') {
      const payload = await api.fileText(file.id)
      setText(payload.content ?? '')
    }
  }

  function onDrop(event: DragEvent) {
    event.preventDefault()
    setDragging(false)
    void upload(event.dataTransfer.files)
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1>{mediaOnly ? 'Media' : 'Files'}</h1>
          <p className="mt-1 text-sm text-muted">
            {mediaOnly
              ? 'Images you can attach to notes and projects.'
              : 'Files you keep, and can attach to notes, projects, and tasks.'}
          </p>
        </div>
        <label className="inline-flex h-9 cursor-pointer items-center bg-accent px-3 text-sm font-semibold text-accent-foreground hover:opacity-90">
          Upload files
          <input className="hidden" type="file" multiple onChange={(event) => event.target.files && void upload(event.target.files)} />
        </label>
      </div>

      <div
        className={`border border-dashed p-4 text-sm ${dragging ? 'border-foreground bg-selected' : 'border-border'}`}
        onDragOver={(event) => {
          event.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={onDrop}
      >
        Drop files here to upload them into the current folder.
      </div>

      {error ? <p className="text-sm text-danger">{error}</p> : null}

      <div className="grid gap-4 lg:grid-cols-[220px_1fr]">
        <Card className="space-y-3">
          <button type="button" className="text-sm font-medium" onClick={() => setFolderId('')}>
            All files
          </button>
          <ul className="space-y-1 text-sm">
            {visibleFolders.map((folder) => (
              <li key={folder.id} className="flex items-center justify-between gap-2">
                <button type="button" className="text-accent" onClick={() => setFolderId(folder.id)}>
                  {folder.name}
                </button>
                <button type="button" className="text-xs text-muted" onClick={() => void api.deleteFolder(folder.id).then(load)}>
                  Delete
                </button>
              </li>
            ))}
          </ul>
          <form className="space-y-2" onSubmit={onCreateFolder}>
            <div className="space-y-1">
              <Label htmlFor="library-folder">Folder name</Label>
              <Input id="library-folder" value={folderName} onChange={(event) => setFolderName(event.target.value)} />
            </div>
            <Button size="sm" type="submit">
              Create folder
            </Button>
          </form>
        </Card>

        <div className="space-y-4">
          <div className="space-y-1">
            <Label htmlFor="library-search">Search files</Label>
            <Input id="library-search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Filename, description, or extracted text" />
          </div>
          {files.length === 0 ? <p className="text-muted">No files in this folder.</p> : null}
          <div className="grid grid-cols-1 gap-8 sm:grid-cols-2 xl:grid-cols-3">
            {files.map((file) => (
              <article key={file.id} className="min-w-0">
                <FilePreview file={file} text={snippets[file.id]} onOpen={() => void openFile(file)} />
                <button type="button" className="mt-3 block max-w-full truncate text-left font-medium underline underline-offset-4" onClick={() => void openFile(file)}>
                  {file.name}
                </button>
                <p className="mt-1 text-xs text-muted">
                  {file.is_pinned ? 'Pinned, ' : ''}
                  {file.extension || 'file'}, {formatSize(file.size_bytes)}, {new Date(file.created_at).toLocaleDateString()}
                </p>
                <div className="mt-2 flex flex-wrap gap-3">
                  <a className="text-sm underline underline-offset-4" href={`/api/v1/files/${file.id}/download`}>
                    Download
                  </a>
                  <button type="button" className="text-sm text-muted hover:text-foreground" onClick={() => void api.updateFile(file.id, { is_pinned: !file.is_pinned }).then(load)}>
                    {file.is_pinned ? 'Unpin' : 'Pin'}
                  </button>
                  <button type="button" className="text-sm text-muted hover:text-foreground" onClick={() => void api.deleteFile(file.id).then(load)}>
                    Delete
                  </button>
                </div>
              </article>
            ))}
          </div>
        </div>
      </div>

      {selected ? (
        <div className="fixed inset-0 z-40 flex items-center justify-center bg-foreground/40 p-4">
          <Card className="max-h-[90vh] w-full max-w-[800px] overflow-auto space-y-3 bg-card px-6">
            <div className="flex items-start justify-between gap-3">
              <div>
                <h2>{selected.name}</h2>
                <p className="text-xs text-muted">
                  {selected.mime_type}, {formatSize(selected.size_bytes)}
                  {selected.width && selected.height ? `, ${selected.width}×${selected.height}` : ''}
                </p>
              </div>
              <Button size="sm" variant="ghost" onClick={() => setSelected(null)}>
                Close
              </Button>
            </div>
            {selected.kind === 'image' ? <img src={`/api/v1/files/${selected.id}/preview`} alt={selected.name} className="max-h-[50vh] w-full object-contain" /> : null}
            {selected.extension === 'pdf' ? <iframe title={selected.name} src={`/api/v1/files/${selected.id}/preview`} className="h-[50vh] w-full rounded-md border border-border" /> : null}
            {selected.kind === 'video' ? <video controls src={`/api/v1/files/${selected.id}/preview`} className="w-full" /> : null}
            {selected.kind === 'audio' ? <audio controls src={`/api/v1/files/${selected.id}/preview`} className="w-full" /> : null}
            {text ? <pre className="max-h-64 overflow-auto whitespace-pre-wrap rounded-md bg-background p-3 text-sm">{text}</pre> : null}
            <div className="space-y-1">
              <Label htmlFor="file-name">Name</Label>
              <Input
                id="file-name"
                value={selected.name}
                onChange={(event) => setSelected({ ...selected, name: event.target.value })}
                onBlur={() => void api.updateFile(selected.id, { name: selected.name }).then(load)}
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="file-description">Description</Label>
              <Textarea
                id="file-description"
                value={selected.description ?? ''}
                onChange={(event) => setSelected({ ...selected, description: event.target.value })}
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="file-folder">Folder</Label>
            <select
              id="file-folder"
              className="w-full"
              value={selected.folder_id ?? ''}
              onChange={(event) => setSelected({ ...selected, folder_id: event.target.value || null })}
            >
              <option value="">No folder</option>
              {folders.map((folder) => (
                <option key={folder.id} value={folder.id}>
                  {folder.name}
                </option>
              ))}
            </select>
            </div>
            <div className="space-y-1">
              <Label htmlFor="file-project">Project</Label>
            <select
              id="file-project"
              className="w-full"
              value={selected.project_id ?? ''}
              onChange={(event) => setSelected({ ...selected, project_id: event.target.value || null })}
            >
              <option value="">No project</option>
              {projects.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
            </div>
            <TagPicker
              tags={tags}
              selected={selected.tags.map((tag) => tag.id)}
              onChange={(ids) => setSelected({ ...selected, tags: tags.filter((tag) => ids.includes(tag.id)) })}
              onCreated={(tag) => setTags((current) => [...current, tag])}
            />
            <div className="flex flex-wrap gap-2">
              <Button
                onClick={() =>
                  void api
                    .updateFile(selected.id, {
                      name: selected.name,
                      description: selected.description,
                      folder_id: selected.folder_id,
                      project_id: selected.project_id,
                      tag_ids: selected.tags.map((tag) => tag.id),
                    })
                    .then((file) => {
                      setSelected(file)
                      return load()
                    })
                }
              >
                Save details
              </Button>
              <Button
                variant="outline"
                onClick={() => {
                  void navigator.clipboard.writeText(`/api/v1/files/${selected.id}/preview`)
                }}
              >
                Copy reference
              </Button>
            </div>
          </Card>
        </div>
      ) : null}
    </div>
  )
}

function FilePreview({ file, text, onOpen }: { file: LibraryFile; text?: string; onOpen: () => void }) {
  const frame = 'flex h-52 w-full items-center justify-center bg-background'

  if (file.kind === 'image') {
    return (
      <button type="button" className={`${frame} overflow-hidden`} onClick={onOpen}>
        <img src={`/api/v1/files/${file.id}/thumb`} alt={file.name} className="h-full w-full object-contain" />
      </button>
    )
  }

  if (file.kind === 'video') {
    return (
      <div className="bg-background">
        <video className="h-52 w-full object-contain" src={`/api/v1/files/${file.id}/preview`} controls preload="metadata" playsInline />
      </div>
    )
  }

  if (file.kind === 'audio') {
    return (
      <div className={`${frame} px-4`}>
        <audio className="w-full" src={`/api/v1/files/${file.id}/preview`} controls preload="metadata" />
      </div>
    )
  }

  if (file.extension === 'pdf') {
    return <iframe title={file.name} src={`/api/v1/files/${file.id}/preview`} className="h-52 w-full bg-background" />
  }

  if (text?.trim()) {
    return (
      <button type="button" className={`${frame} items-start overflow-hidden p-0 text-left`} onClick={onOpen}>
        <pre className="h-full w-full overflow-hidden whitespace-pre-wrap p-4 font-serif text-base leading-relaxed text-foreground">{text}</pre>
      </button>
    )
  }

  return (
    <button type="button" className={frame} onClick={onOpen}>
      <span className="font-serif text-3xl text-muted">{file.extension || 'file'}</span>
    </button>
  )
}
