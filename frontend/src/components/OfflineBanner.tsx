import { useEffect, useState } from 'react'
import { flushOfflineQueue } from '@/lib/api'
import { listQueue } from '@/lib/offline'

export function OfflineBanner() {
  const [offline, setOffline] = useState(!navigator.onLine)
  const [pending, setPending] = useState(0)

  async function refresh() {
    setOffline(!navigator.onLine)
    setPending((await listQueue()).length)
  }

  useEffect(() => {
    void refresh()
    const onChange = () => {
      void refresh()
    }
    const onOnline = () => {
      void flushOfflineQueue()
        .then(() => window.location.reload())
        .catch(() => refresh())
    }
    window.addEventListener('online', onOnline)
    window.addEventListener('offline', onChange)
    window.addEventListener('rigit-offline-change', onChange)
    return () => {
      window.removeEventListener('online', onOnline)
      window.removeEventListener('offline', onChange)
      window.removeEventListener('rigit-offline-change', onChange)
    }
  }, [])

  if (!offline && pending === 0) return null

  return (
    <div className="border-b border-border px-4 py-2 text-sm text-danger">
      {offline ? 'You are offline. What is already here stays readable, and new changes will sync later.' : `${pending} change${pending === 1 ? '' : 's'} waiting to sync.`}
    </div>
  )
}
