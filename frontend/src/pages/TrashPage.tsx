import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type LibraryFile } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'

export function TrashPage() {
  const [files, setFiles] = useState<LibraryFile[]>([])

  async function load() {
    const data = await api.trash()
    setFiles(data.files)
  }

  useEffect(() => {
    void load()
  }, [])

  return (
    <div className="space-y-6">
      <div>
        <h1>Trash</h1>
        <p className="mt-1 text-sm">Restore deleted files, or open the archive for tasks, notes, and projects.</p>
      </div>
      <Link to="/archive" className="text-sm text-accent-text">
        Open archive
      </Link>
      <div className="space-y-3">
        {files.map((file) => (
          <Card key={file.id} className="flex items-center justify-between gap-3">
            <div>
              <p className="font-medium">{file.name}</p>
              <p className="text-xs text-muted">{file.extension || 'file'}</p>
            </div>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" onClick={() => void api.restoreFile(file.id).then(load)}>
                Restore
              </Button>
              <Button size="sm" variant="ghost" onClick={() => void api.deleteFile(file.id, true).then(load)}>
                Delete forever
              </Button>
            </div>
          </Card>
        ))}
      </div>
    </div>
  )
}
