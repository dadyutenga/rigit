export type QueueItem = {
  id: string
  path: string
  method: string
  body?: string
  headers?: Record<string, string>
  attempts: number
  status: 'pending' | 'failed'
  error?: string
  createdAt: number
}

export function isNetworkFailure(error: unknown, online: boolean) {
  if (!online) return true
  return error instanceof TypeError
}

export function shouldQueueMutation(method: string, error: unknown, online: boolean) {
  const verb = method.toUpperCase()
  if (verb === 'GET' || verb === 'HEAD') return false
  return isNetworkFailure(error, online)
}

export function classifyFlushStatus(status: number) {
  if (status >= 200 && status < 300) return 'done' as const
  if (status === 409 || status === 412 || (status >= 400 && status < 500 && status !== 408 && status !== 429)) {
    return 'failed' as const
  }
  return 'retry' as const
}

export const MAX_FLUSH_ATTEMPTS = 3
