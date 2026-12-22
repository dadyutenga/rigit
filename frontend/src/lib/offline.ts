const DB_NAME = 'rigit-offline'
const CACHE_STORE = 'responses'
const QUEUE_STORE = 'queue'

export type QueuedMutation = {
  id: string
  path: string
  method: string
  body?: string
  headers?: Record<string, string>
  attempts?: number
  status?: 'pending' | 'failed'
  error?: string
  createdAt: number
}

function openDb(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, 1)
    request.onupgradeneeded = () => {
      const db = request.result
      if (!db.objectStoreNames.contains(CACHE_STORE)) db.createObjectStore(CACHE_STORE)
      if (!db.objectStoreNames.contains(QUEUE_STORE)) db.createObjectStore(QUEUE_STORE, { keyPath: 'id' })
    }
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error)
  })
}

async function withStore<T>(store: string, mode: IDBTransactionMode, run: (store: IDBObjectStore) => IDBRequest<T> | void): Promise<T | void> {
  const db = await openDb()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(store, mode)
    const objectStore = tx.objectStore(store)
    const request = run(objectStore)
    tx.oncomplete = () => resolve(request ? request.result : undefined)
    tx.onerror = () => reject(tx.error)
  })
}

export async function cacheResponse(path: string, data: unknown) {
  await withStore(CACHE_STORE, 'readwrite', (store) => store.put(data, path))
}

export async function readCached<T>(path: string): Promise<T | undefined> {
  return (await withStore<T>(CACHE_STORE, 'readonly', (store) => store.get(path))) as T | undefined
}

export async function enqueueMutation(item: Omit<QueuedMutation, 'id' | 'createdAt'>) {
  const queued: QueuedMutation = {
    ...item,
    id: crypto.randomUUID(),
    createdAt: Date.now(),
  }
  await withStore(QUEUE_STORE, 'readwrite', (store) => store.put(queued))
  window.dispatchEvent(new Event('rigit-offline-change'))
}

export async function listQueue(): Promise<QueuedMutation[]> {
  const db = await openDb()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(QUEUE_STORE, 'readonly')
    const request = tx.objectStore(QUEUE_STORE).getAll()
    request.onsuccess = () => resolve((request.result as QueuedMutation[]).sort((a, b) => a.createdAt - b.createdAt))
    request.onerror = () => reject(request.error)
  })
}

export async function removeQueued(id: string) {
  await withStore(QUEUE_STORE, 'readwrite', (store) => store.delete(id))
  window.dispatchEvent(new Event('rigit-offline-change'))
}

export async function updateQueued(item: QueuedMutation) {
  await withStore(QUEUE_STORE, 'readwrite', (store) => store.put(item))
  window.dispatchEvent(new Event('rigit-offline-change'))
}

export async function listFailed(): Promise<QueuedMutation[]> {
  return (await listQueue()).filter((item) => item.status === 'failed')
}

export function isOffline() {
  return typeof navigator !== 'undefined' && navigator.onLine === false
}
