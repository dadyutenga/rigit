import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api, type SearchHit, type Tag } from '@/lib/api'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function SearchPage() {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const type = params.get('type') ?? ''
  const tagId = params.get('tag_id') ?? ''
  const [hits, setHits] = useState<SearchHit[]>([])
  const [tags, setTags] = useState<Tag[]>([])

  useEffect(() => {
    void api.listTags().then(setTags)
  }, [])

  useEffect(() => {
    if (!q) {
      setHits([])
      return
    }
    void api.search(q, type || undefined, tagId || undefined).then(setHits)
  }, [q, type, tagId])

  function href(hit: SearchHit) {
    if (hit.kind === 'task') return `/tasks/${hit.id}`
    if (hit.kind === 'project') return `/projects/${hit.id}`
    if (hit.kind === 'file') return '/library'
    if (hit.kind === 'journal') return '/journal'
    if (hit.kind === 'reading') return '/reading'
    if (hit.kind === 'goal') return '/goals'
    return `/knowledge/${hit.id}`
  }

  return (
    <div className="space-y-6">
      <div>
        <h1>Search</h1>
        <p className="mt-1 text-sm">Find notes, files, tasks, journal entries, reading, and goals. Ctrl+K opens the command palette.</p>
      </div>
      <div className="grid gap-3 md:grid-cols-3">
        <div className="space-y-1">
          <Label htmlFor="search-query">Query</Label>
          <Input id="search-query" value={q} onChange={(event) => setParams({ q: event.target.value, type, tag_id: tagId })} />
        </div>
        <div className="space-y-1">
          <Label htmlFor="search-type">Type</Label>
        <select id="search-type" className="w-full" value={type} onChange={(event) => setParams({ q, type: event.target.value, tag_id: tagId })}>
          <option value="">All types</option>
          <option value="task">Tasks</option>
          <option value="note">Notes</option>
          <option value="inspiration">Inspirations</option>
          <option value="bookmark">Bookmarks</option>
          <option value="project">Projects</option>
          <option value="file">Files</option>
          <option value="journal">Journal</option>
          <option value="reading">Reading</option>
          <option value="goal">Goals</option>
          <option value="quote">Quotes</option>
          <option value="book">Books</option>
          <option value="paper">Papers</option>
        </select>
        </div>
        <div className="space-y-1">
          <Label htmlFor="search-tag">Tag</Label>
        <select id="search-tag" className="w-full" value={tagId} onChange={(event) => setParams({ q, type, tag_id: event.target.value })}>
          <option value="">All tags</option>
          {tags.map((tag) => (
            <option key={tag.id} value={tag.id}>
              {tag.name}
            </option>
          ))}
        </select>
        </div>
      </div>
      <div className="space-y-3">
        {hits.map((hit) => (
          <Card key={`${hit.kind}-${hit.id}`}>
            <Link to={href(hit)} className="font-medium">
              {hit.title}
            </Link>
            <p className="mt-1 text-xs text-muted">
              {hit.kind}
              {hit.type ? `, ${hit.type}` : ''}
            </p>
            {hit.snippet ? <p className="mt-2 text-sm">{hit.snippet}</p> : null}
          </Card>
        ))}
      </div>
    </div>
  )
}
