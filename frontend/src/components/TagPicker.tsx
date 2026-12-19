import { useState } from 'react'
import { api, type Tag } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

export function TagPicker({
  tags,
  selected,
  onChange,
  onCreated,
}: {
  tags: Tag[]
  selected: string[]
  onChange: (ids: string[]) => void
  onCreated: (tag: Tag) => void
}) {
  const [name, setName] = useState('')

  async function createTag() {
    const trimmed = name.trim()
    if (!trimmed) return
    const tag = await api.createTag(trimmed)
    onCreated(tag)
    if (!selected.includes(tag.id)) onChange([...selected, tag.id])
    setName('')
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap gap-2">
        {tags.map((tag) => {
          const active = selected.includes(tag.id)
          return (
            <button
              key={tag.id}
              type="button"
              className={active ? 'tag tag-selected' : 'tag'}
              onClick={() =>
                onChange(active ? selected.filter((id) => id !== tag.id) : [...selected, tag.id])
              }
            >
              {tag.name}
            </button>
          )
        })}
      </div>
      <div className="flex gap-2">
        <Input value={name} onChange={(event) => setName(event.target.value)} placeholder="New tag" />
        <Button type="button" variant="outline" onClick={() => void createTag()}>
          Add
        </Button>
      </div>
    </div>
  )
}
