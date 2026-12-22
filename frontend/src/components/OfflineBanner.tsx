import { useEffect, useState } from 'react'
import { flushOfflineQueue } from '@/lib/api'
import { listFailed, listQueue } from '@/lib/offline'
import { Banner } from '@/components/stripe/views'

export function OfflineBanner() {
  const [offline, setOffline] = useState(!navigator.onLine)
  const [pending, setPending] = useState(0)
  const [failed, setFailed] = useState<string[]>([])
  const [notice, setNotice] = useState('')

  async function refresh() {
    setOffline(!navigator.onLine)
    const queue = await listQueue()
    setPending(queue.filter((item) => item.status !== 'failed').length)
    setFailed((await listFailed()).map((item) => item.error || 'An offline change failed.'))
  }

  useEffect(() => {
    void refresh()
    const onChange = () => {
      void refresh()
    }
    const onNotice = (event: Event) => {
      const detail = (event as CustomEvent<string>).detail
      if (detail) setNotice(detail)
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
    window.addEventListener('rigit-sync-notice', onNotice)
    return () => {
      window.removeEventListener('online', onOnline)
      window.removeEventListener('offline', onChange)
      window.removeEventListener('rigit-offline-change', onChange)
      window.removeEventListener('rigit-sync-notice', onNotice)
    }
  }, [])

  if (!offline && pending === 0 && failed.length === 0 && !notice) return null

  return (
    <Banner tone={failed.length > 0 || offline ? 'caution' : 'info'}>
      {offline ? 'You are offline. What is already here stays readable, and new changes will sync later.' : null}
      {!offline && pending > 0 ? `${pending} change${pending === 1 ? '' : 's'} waiting to sync.` : null}
      {failed.length > 0 ? ` ${failed[0]}` : null}
      {notice ? ` ${notice}` : null}
    </Banner>
  )
}
