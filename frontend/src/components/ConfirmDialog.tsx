import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'

export function ConfirmDialog({
  title,
  body,
  confirmLabel = 'Delete',
  onConfirm,
  onCancel,
}: {
  title: string
  body: string
  confirmLabel?: string
  onConfirm: () => void
  onCancel: () => void
}) {
  return (
    <div className="dialog-backdrop fixed inset-0 z-40 flex items-center justify-center bg-foreground/40 p-4">
      <Card className="dialog-panel w-full max-w-md space-y-4 bg-card px-6 py-5" role="alertdialog" aria-modal="true" aria-labelledby="confirm-title">
        <h2 id="confirm-title">{title}</h2>
        <p className="text-sm text-muted">{body}</p>
        <div className="flex flex-wrap gap-2">
          <Button variant="danger" onClick={onConfirm}>
            {confirmLabel}
          </Button>
          <Button variant="outline" onClick={onCancel}>
            Cancel
          </Button>
        </div>
      </Card>
    </div>
  )
}
