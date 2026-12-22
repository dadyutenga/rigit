import { cacheResponse, enqueueMutation, isOffline, listQueue, readCached, removeQueued, updateQueued } from '@/lib/offline'
import { classifyFlushStatus, MAX_FLUSH_ATTEMPTS, shouldQueueMutation } from '@/lib/sync'

const seenUpdatedAt = new Map<string, string>()

export type ApiError = {
  code: string
  message: string
}

export type Envelope<T> = {
  data: T | null
  error: ApiError | null
}

export type User = {
  id: string
  email: string
}

export type Tag = {
  id: string
  name: string
}

export type Project = {
  id: string
  name: string
  description: string | null
  status: 'active' | 'completed' | 'archived'
  created_at: string
  updated_at: string
}

export type Task = {
  id: string
  project_id: string | null
  title: string
  description: string | null
  status: 'todo' | 'in_progress' | 'done'
  priority: 'low' | 'medium' | 'high' | 'urgent'
  due_date: string | null
  parent_id?: string | null
  due_at?: string | null
  recurrence?: string
  recurrence_rule?: string | null
  completed_at: string | null
  created_at: string
  updated_at: string
  archived_at: string | null
  tags: Tag[]
}

export type VoiceClip = {
  id: string
  name: string
  mime_type: string
  duration_seconds: number | null
  created_at: string
}

export type KnowledgeType =
  | 'note'
  | 'inspiration'
  | 'bookmark'
  | 'quote'
  | 'person'
  | 'book'
  | 'paper'
  | 'website'
  | 'video'
  | 'article'
  | 'product'
  | 'technology'
  | 'idea'

export type KnowledgeItem = {
  id: string
  project_id: string | null
  type: KnowledgeType
  title: string
  content: string | null
  source_url: string | null
  is_pinned: boolean
  folder_id?: string | null
  category?: string | null
  is_favorite?: boolean
  cover_file_id?: string | null
  word_count?: number
  reading_minutes?: number
  created_at: string
  updated_at: string
  archived_at: string | null
  tags: Tag[]
  voice_notes?: VoiceClip[]
}

export type SearchHit = {
  id: string
  kind: 'task' | 'project' | 'knowledge' | 'file' | 'journal' | 'reading' | 'goal'
  type?: string
  title: string
  snippet?: string | null
  status?: string
  updated_at: string
}

export type Folder = {
  id: string
  parent_id: string | null
  scope: string
  name: string
}

export type LibraryFile = {
  id: string
  folder_id: string | null
  project_id: string | null
  name: string
  original_name: string
  extension: string
  mime_type: string
  size_bytes: number
  description: string | null
  width: number | null
  height: number | null
  duration_seconds?: number | null
  is_pinned: boolean
  kind: string
  created_at: string
  updated_at: string
  deleted_at: string | null
  tags: Tag[]
}

export type ChecklistItem = {
  id: string
  title: string
  is_done: boolean
  position?: number
}

export type KnowledgeVersion = {
  id: string
  title: string
  content: string | null
  created_at: string
}

export type LinkedNote = {
  id: string
  title: string
  type: string
}

export type JournalEntry = {
  id: string | null
  date: string
  content: string
  updated_at?: string
}

export type ReadingItem = {
  id: string
  kind: 'article' | 'book' | 'paper'
  title: string
  author: string | null
  source_url: string | null
  status: 'queued' | 'reading' | 'finished'
  notes: string | null
  created_at: string
  updated_at: string
}

export type Goal = {
  id: string
  title: string
  description: string | null
  status: 'active' | 'completed' | 'archived'
  target_date: string | null
  created_at: string
  milestones: { id: string; title: string; is_done: boolean }[]
}

export type Template = {
  id: string
  kind: 'note' | 'project' | 'task'
  name: string
  content: string
  created_at: string
}

export type Reminder = {
  id: string
  task_id: string | null
  title: string
  remind_at: string
  is_done: boolean
  created_at: string
  snoozed_until?: string | null
  due?: boolean
}

export type ActivityEvent = {
  id: string
  kind: string
  entity_type: string
  entity_id: string | null
  title: string
  created_at: string
}

export type Analytics = {
  total_bytes: number
  file_count: number
  by_extension: { extension: string; count: number; size_bytes: number }[]
}

export type StorageStatus = {
  backend: 'r2' | 'local' | string
  bucket: string
  endpoint: string
  region: string
  path: string
  access_key_hint: string
  secret_configured: boolean
  quota_bytes: number
  reachable: boolean
}

export type DashboardData = {
  today_tasks: Task[]
  overdue_tasks: Task[]
  active_projects: Project[]
  recent_items: KnowledgeItem[]
}

export type ArchiveData = {
  tasks: Task[]
  knowledge: KnowledgeItem[]
  projects: Project[]
  limit?: number
  offset?: number
  next_offset?: number | null
}

export type Preferences = {
  timezone: string
  daily_digest_enabled: boolean
  daily_digest_time: string
  reminder_emails_enabled: boolean
  landing_page: string
  calendar_feed_configured: boolean
}

export type TodayData = {
  date: string
  due_tasks: Task[]
  overdue_tasks: Task[]
  reminders: Reminder[]
  goals: { id: string; title: string; target_date: string | null; done_count: number; total_count: number }[]
  journal: JournalEntry & { prompt?: string }
}

let csrfToken = ''

async function parseEnvelope<T>(response: Response): Promise<T> {
  const payload = (await response.json()) as Envelope<T>
  if (!response.ok || payload.error) {
    throw new Error(payload.error?.message ?? 'Request failed')
  }
  return payload.data as T
}

export async function ensureCsrf(): Promise<string> {
  const response = await fetch('/api/v1/auth/csrf', { credentials: 'include' })
  const data = await parseEnvelope<{ csrf_token: string }>(response)
  csrfToken = data.csrf_token
  return csrfToken
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const method = (init.method ?? 'GET').toUpperCase()
  const headers = new Headers(init.headers)
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (method !== 'GET' && method !== 'HEAD') {
    if (!csrfToken) {
      await ensureCsrf()
    }
    headers.set('X-CSRF-Token', csrfToken)
    const stamp = seenUpdatedAt.get(path)
    if (stamp && !headers.has('If-Match')) headers.set('If-Match', stamp)
  }

  try {
    const response = await fetch(path, {
      ...init,
      headers,
      credentials: 'include',
    })

    if (response.status === 403) {
      await ensureCsrf()
      headers.set('X-CSRF-Token', csrfToken)
      const retry = await fetch(path, {
        ...init,
        headers,
        credentials: 'include',
      })
      const data = await parseEnvelope<T>(retry)
      rememberUpdatedAt(path, data)
      if (method === 'GET') await cacheResponse(path, data)
      return data
    }

    const data = await parseEnvelope<T>(response)
    rememberUpdatedAt(path, data)
    if (method === 'GET') await cacheResponse(path, data)
    return data
  } catch (error) {
    if (method === 'GET' && (isOffline() || error instanceof TypeError)) {
      const cached = await readCached<T>(path)
      if (cached !== undefined) return cached
    } else if (shouldQueueMutation(method, error, navigator.onLine)) {
      const stored: Record<string, string> = {}
      headers.forEach((value, key) => {
        stored[key] = value
      })
      await enqueueMutation({
        path,
        method,
        body: typeof init.body === 'string' ? init.body : undefined,
        headers: stored,
      })
      window.dispatchEvent(new CustomEvent('rigit-sync-notice', { detail: 'Saved offline. It will sync when you reconnect.' }))
      return { queued: true } as T
    }
    throw error
  }
}

function rememberUpdatedAt(path: string, data: unknown) {
  if (!data || typeof data !== 'object') return
  const updated = (data as { updated_at?: unknown }).updated_at
  if (typeof updated === 'string' && updated) seenUpdatedAt.set(path.split('?')[0], updated)
  if (path.startsWith('/api/v1/journal') && typeof updated === 'string') {
    seenUpdatedAt.set('/api/v1/journal', updated)
  }
}

export async function flushOfflineQueue() {
  const items = await listQueue()
  const notices: string[] = []
  for (const item of items) {
    if (item.status === 'failed') continue
    if (!csrfToken) await ensureCsrf()
    let attempts = item.attempts ?? 0
    let finished = false
    while (!finished && attempts < MAX_FLUSH_ATTEMPTS) {
      attempts += 1
      try {
        const headers = new Headers(item.headers ?? {})
        if (!headers.has('Content-Type') && item.body) headers.set('Content-Type', 'application/json')
        headers.set('X-CSRF-Token', csrfToken)
        const response = await fetch(item.path, {
          method: item.method,
          credentials: 'include',
          headers,
          body: item.body,
        })
        const outcome = classifyFlushStatus(response.status)
        if (outcome === 'done') {
          await removeQueued(item.id)
          finished = true
          continue
        }
        if (outcome === 'failed') {
          const message =
            response.status === 409 || response.status === 412
              ? 'A newer change on the server was kept. Your offline edit was not applied.'
              : 'An offline change could not be synced.'
          await updateQueued({ ...item, attempts, status: 'failed', error: message })
          notices.push(message)
          finished = true
          continue
        }
        if (attempts >= MAX_FLUSH_ATTEMPTS) {
          const message = 'An offline change failed after several tries.'
          await updateQueued({ ...item, attempts, status: 'failed', error: message })
          notices.push(message)
          finished = true
        } else {
          await updateQueued({ ...item, attempts, status: 'pending' })
        }
      } catch {
        if (attempts >= MAX_FLUSH_ATTEMPTS) {
          const message = 'An offline change could not reach the server.'
          await updateQueued({ ...item, attempts, status: 'failed', error: message })
          notices.push(message)
          finished = true
        } else {
          await updateQueued({ ...item, attempts, status: 'pending' })
        }
      }
    }
  }
  if (notices.length > 0) {
    window.dispatchEvent(new CustomEvent('rigit-sync-notice', { detail: notices[0] }))
  }
}

function query(params: Record<string, string | undefined>) {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value) search.set(key, value)
  }
  const encoded = search.toString()
  return encoded ? `?${encoded}` : ''
}

export async function downloadExport(format: 'json' | 'markdown') {
  const response = await fetch(`/api/v1/export?format=${format}`, { credentials: 'include' })
  if (!response.ok) {
    throw new Error('Export failed')
  }
  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = format === 'markdown' ? 'rigit-export.md' : 'rigit-export.json'
  link.click()
  URL.revokeObjectURL(url)
}

export const api = {
  setupStatus: () => request<{ needs_setup: boolean }>('/api/v1/auth/setup-status'),
  me: () => request<User>('/api/v1/auth/me'),
  setup: (email: string, password: string, setupToken: string) =>
    request<User>('/api/v1/auth/setup', {
      method: 'POST',
      body: JSON.stringify({ email, password, setup_token: setupToken }),
    }),
  login: (email: string, password: string) =>
    request<User>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  forgotPassword: (email: string) =>
    request<{ message: string }>('/api/v1/auth/forgot-password', {
      method: 'POST',
      body: JSON.stringify({ email }),
    }),
  resetPassword: (token: string, password: string) =>
    request<{ ok: boolean }>('/api/v1/auth/reset-password', {
      method: 'POST',
      body: JSON.stringify({ token, password }),
    }),
  logout: () =>
    request<{ ok: boolean }>('/api/v1/auth/logout', {
      method: 'POST',
    }),
  dashboard: (today: string) => request<DashboardData>(`/api/v1/dashboard?today=${today}`),
  archive: (offset = 0, limit = 50) => request<ArchiveData>(`/api/v1/archive?limit=${limit}&offset=${offset}`),
  today: (date: string) => request<TodayData>(`/api/v1/today?date=${date}`),
  preferences: () => request<Preferences>('/api/v1/preferences'),
  savePreferences: (body: Partial<Preferences>) =>
    request<Preferences>('/api/v1/preferences', {
      method: 'PATCH',
      body: JSON.stringify({
        timezone: body.timezone,
        daily_digest_enabled: body.daily_digest_enabled,
        daily_digest_time: body.daily_digest_time,
        reminder_emails_enabled: body.reminder_emails_enabled,
        landing_page: body.landing_page,
      }),
    }),
  testDigest: () => request<{ ok: boolean }>('/api/v1/digest/test', { method: 'POST' }),
  rotateCalendarFeed: () => request<{ token: string }>('/api/v1/calendar-feed', { method: 'POST' }),
  revokeCalendarFeed: () => request<{ ok: boolean }>('/api/v1/calendar-feed', { method: 'DELETE' }),
  search: (q: string, type?: string, tagId?: string, extension?: string) =>
    request<SearchHit[]>(`/api/v1/search${query({ q, type, tag_id: tagId, extension })}`),
  listProjects: (status?: string) => request<Project[]>(`/api/v1/projects${query({ status })}`),
  getProject: (id: string) => request<Project>(`/api/v1/projects/${id}`),
  createProject: (body: Partial<Project>) =>
    request<Project>('/api/v1/projects', { method: 'POST', body: JSON.stringify(body) }),
  updateProject: (id: string, body: Partial<Project>) =>
    request<Project>(`/api/v1/projects/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  archiveProject: (id: string) => request<Project>(`/api/v1/projects/${id}`, { method: 'DELETE' }),
  restoreProject: (id: string) =>
    request<Project>(`/api/v1/projects/${id}/restore`, { method: 'POST' }),
  deleteProject: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/projects/${id}?permanent=true`, { method: 'DELETE' }),
  listTasks: (params: Record<string, string | undefined> = {}) =>
    request<Task[]>(`/api/v1/tasks${query(params)}`),
  getTask: (id: string) => request<Task>(`/api/v1/tasks/${id}`),
  createTask: (body: Record<string, unknown>) =>
    request<Task>('/api/v1/tasks', { method: 'POST', body: JSON.stringify(body) }),
  updateTask: (id: string, body: Record<string, unknown>) =>
    request<Task>(`/api/v1/tasks/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  archiveTask: (id: string) => request<Task>(`/api/v1/tasks/${id}`, { method: 'DELETE' }),
  restoreTask: (id: string) => request<Task>(`/api/v1/tasks/${id}/restore`, { method: 'POST' }),
  deleteTask: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/tasks/${id}?permanent=true`, { method: 'DELETE' }),
  listKnowledge: (params: Record<string, string | undefined> = {}) =>
    request<KnowledgeItem[]>(`/api/v1/knowledge${query(params)}`),
  getKnowledge: (id: string) => request<KnowledgeItem>(`/api/v1/knowledge/${id}`),
  createKnowledge: (body: Record<string, unknown>) =>
    request<KnowledgeItem>('/api/v1/knowledge', { method: 'POST', body: JSON.stringify(body) }),
  updateKnowledge: (id: string, body: Record<string, unknown>) =>
    request<KnowledgeItem>(`/api/v1/knowledge/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  archiveKnowledge: (id: string) => request<KnowledgeItem>(`/api/v1/knowledge/${id}`, { method: 'DELETE' }),
  restoreKnowledge: (id: string) =>
    request<KnowledgeItem>(`/api/v1/knowledge/${id}/restore`, { method: 'POST' }),
  deleteKnowledge: (id: string) =>
    request<{ ok: boolean }>(`/api/v1/knowledge/${id}?permanent=true`, { method: 'DELETE' }),
  listTags: () => request<Tag[]>('/api/v1/tags'),
  createTag: (name: string) =>
    request<Tag>('/api/v1/tags', { method: 'POST', body: JSON.stringify({ name }) }),
  deleteTag: (id: string) => request<{ ok: boolean }>(`/api/v1/tags/${id}`, { method: 'DELETE' }),
  calendar: (month: string) => request<{ month: string; tasks: Task[] }>(`/api/v1/calendar?month=${month}`),
  recommendations: () => request<RecommendationData>('/api/v1/recommendations'),
  listTokens: () => request<ApiToken[]>('/api/v1/tokens'),
  createToken: (name: string, scopes: string[] = ['read', 'capture:write']) =>
    request<ApiToken>('/api/v1/tokens', { method: 'POST', body: JSON.stringify({ name, scopes, expires_in_days: 90 }) }),
  deleteToken: (id: string) => request<{ ok: boolean }>(`/api/v1/tokens/${id}`, { method: 'DELETE' }),
  listFolders: (scope = 'files') => request<Folder[]>(`/api/v1/folders${query({ scope })}`),
  createFolder: (body: { name: string; parent_id?: string | null; scope?: string }) =>
    request<Folder>('/api/v1/folders', { method: 'POST', body: JSON.stringify(body) }),
  deleteFolder: (id: string) => request<{ ok: boolean }>(`/api/v1/folders/${id}`, { method: 'DELETE' }),
  listFiles: (params: Record<string, string | undefined> = {}) =>
    request<LibraryFile[]>(`/api/v1/files${query(params)}`),
  getFile: (id: string) => request<LibraryFile>(`/api/v1/files/${id}`),
  updateFile: (id: string, body: Record<string, unknown>) =>
    request<LibraryFile>(`/api/v1/files/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteFile: (id: string, permanent = false) =>
    request<{ ok: boolean }>(`/api/v1/files/${id}${permanent ? '?permanent=true' : ''}`, { method: 'DELETE' }),
  restoreFile: (id: string) => request<{ ok: boolean }>(`/api/v1/files/${id}/restore`, { method: 'POST' }),
  fileText: (id: string) => request<{ name: string; extension: string; content: string | null }>(`/api/v1/files/${id}/text`),
  linkFile: (id: string, body: Record<string, unknown>) =>
    request<{ ok: boolean }>(`/api/v1/files/${id}/links`, { method: 'POST', body: JSON.stringify(body) }),
  uploadFiles: (files: File[], extra: Record<string, string> = {}, onProgress?: (percent: number) => void) =>
    uploadFiles(files, extra, onProgress),
  createVoiceNote: (
    file: File,
    fields: {
      duration_seconds: number
      title?: string
      content?: string
      folder_id?: string | null
      project_id?: string | null
    },
  ) => {
    const body = new FormData()
    body.append('file', file)
    body.append('duration_seconds', String(fields.duration_seconds))
    if (fields.title !== undefined) body.append('title', fields.title)
    if (fields.content !== undefined) body.append('content', fields.content)
    if (fields.folder_id) body.append('folder_id', fields.folder_id)
    if (fields.project_id) body.append('project_id', fields.project_id)
    return postMultipart<KnowledgeItem>('/api/v1/knowledge/voice', body)
  },
  attachVoiceNote: (id: string, file: File, duration: number) => {
    const body = new FormData()
    body.append('file', file)
    body.append('duration_seconds', String(duration))
    return postMultipart<VoiceClip>(`/api/v1/knowledge/${id}/voice`, body)
  },
  deleteVoiceNote: (noteId: string, fileId: string) =>
    request<{ ok: boolean }>(`/api/v1/knowledge/${noteId}/voice/${fileId}`, { method: 'DELETE' }),
  knowledgeVersions: (id: string) => request<KnowledgeVersion[]>(`/api/v1/knowledge/${id}/versions`),
  restoreKnowledgeVersion: (id: string, versionId: string) =>
    request<KnowledgeItem>(`/api/v1/knowledge/${id}/versions/restore`, {
      method: 'POST',
      body: JSON.stringify({ version_id: versionId }),
    }),
  knowledgeLinks: (id: string) =>
    request<{ outgoing: LinkedNote[]; backlinks: LinkedNote[]; related: LinkedNote[] }>(`/api/v1/knowledge/${id}/links`),
  listChecklist: (id: string) => request<ChecklistItem[]>(`/api/v1/tasks/${id}/checklist`),
  addChecklistItem: (id: string, title: string) =>
    request<ChecklistItem>(`/api/v1/tasks/${id}/checklist`, { method: 'POST', body: JSON.stringify({ title }) }),
  updateChecklistItem: (id: string, body: Record<string, unknown>) =>
    request<{ ok: boolean }>(`/api/v1/checklist/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteChecklistItem: (id: string) => request<{ ok: boolean }>(`/api/v1/checklist/${id}`, { method: 'DELETE' }),
  taskEvents: (id: string) => request<{ id: string; kind: string; detail: string | null; created_at: string }[]>(`/api/v1/tasks/${id}/events`),
  listSubtasks: (id: string) => request<Task[]>(`/api/v1/tasks/${id}/subtasks`),
  getJournal: (date: string) => request<JournalEntry>(`/api/v1/journal${query({ date })}`),
  saveJournal: (date: string, content: string) =>
    request<JournalEntry>('/api/v1/journal', { method: 'PUT', body: JSON.stringify({ date, content }) }),
  listReading: () => request<ReadingItem[]>('/api/v1/reading'),
  createReading: (body: Record<string, unknown>) =>
    request<ReadingItem>('/api/v1/reading', { method: 'POST', body: JSON.stringify(body) }),
  updateReading: (id: string, body: Record<string, unknown>) =>
    request<{ ok: boolean }>(`/api/v1/reading/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteReading: (id: string) => request<{ ok: boolean }>(`/api/v1/reading/${id}`, { method: 'DELETE' }),
  listGoals: () => request<Goal[]>('/api/v1/goals'),
  createGoal: (body: Record<string, unknown>) =>
    request<Goal>('/api/v1/goals', { method: 'POST', body: JSON.stringify(body) }),
  updateGoal: (id: string, body: Record<string, unknown>) =>
    request<{ ok: boolean }>(`/api/v1/goals/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  addMilestone: (id: string, title: string) =>
    request<{ id: string; title: string; is_done: boolean }>(`/api/v1/goals/${id}/milestones`, {
      method: 'POST',
      body: JSON.stringify({ title }),
    }),
  updateMilestone: (id: string, isDone: boolean) =>
    request<{ ok: boolean }>(`/api/v1/milestones/${id}`, { method: 'PATCH', body: JSON.stringify({ is_done: isDone }) }),
  listTemplates: () => request<Template[]>('/api/v1/templates'),
  createTemplate: (body: Record<string, unknown>) =>
    request<Template>('/api/v1/templates', { method: 'POST', body: JSON.stringify(body) }),
  deleteTemplate: (id: string) => request<{ ok: boolean }>(`/api/v1/templates/${id}`, { method: 'DELETE' }),
  listReminders: (due = false) => request<Reminder[]>(`/api/v1/reminders${due ? '?due=true' : ''}`),
  createReminder: (body: Record<string, unknown>) =>
    request<Reminder>('/api/v1/reminders', { method: 'POST', body: JSON.stringify(body) }),
  updateReminder: (id: string, body: { is_done?: boolean; snooze_minutes?: number }) =>
    request<{ ok: boolean }>(`/api/v1/reminders/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteReminder: (id: string) => request<{ ok: boolean }>(`/api/v1/reminders/${id}`, { method: 'DELETE' }),
  deleteGoal: (id: string) => request<{ ok: boolean }>(`/api/v1/goals/${id}`, { method: 'DELETE' }),
  activity: () => request<ActivityEvent[]>('/api/v1/activity'),
  trash: () => request<{ files: LibraryFile[] }>('/api/v1/trash'),
  analytics: () => request<Analytics>('/api/v1/analytics'),
  storage: () => request<StorageStatus>('/api/v1/storage'),
  importWorkspace: (file: File) => importWorkspace(file),
}

function rejectOfflineUpload() {
  if (!navigator.onLine) {
    throw new Error('Uploads need a connection. Reconnect and try again.')
  }
}

async function postMultipart<T>(path: string, body: FormData): Promise<T> {
  rejectOfflineUpload()
  if (!csrfToken) await ensureCsrf()

  const send = () =>
    new Promise<T>((resolve, reject) => {
      const xhr = new XMLHttpRequest()
      xhr.open('POST', path)
      xhr.withCredentials = true
      xhr.setRequestHeader('X-CSRF-Token', csrfToken)
      xhr.onload = () => {
        try {
          const payload = JSON.parse(xhr.responseText) as Envelope<T>
          if (xhr.status === 403) {
            reject(Object.assign(new Error(payload.error?.message ?? 'Request failed'), { status: 403 }))
            return
          }
          if (xhr.status < 200 || xhr.status >= 300 || payload.error || payload.data == null) {
            reject(new Error(payload.error?.message ?? 'Request failed'))
            return
          }
          resolve(payload.data)
        } catch (err) {
          reject(err instanceof Error ? err : new Error('Could not upload voice note'))
        }
      }
      xhr.onerror = () => reject(new Error('Could not upload voice note'))
      xhr.send(body)
    })

  try {
    return await send()
  } catch (err) {
    if (err instanceof Error && 'status' in err && (err as { status?: number }).status === 403) {
      await ensureCsrf()
      return send()
    }
    throw err
  }
}

export async function uploadFiles(files: File[], extra: Record<string, string> = {}, onProgress?: (percent: number) => void) {
  rejectOfflineUpload()
  if (!csrfToken) await ensureCsrf()
  const body = new FormData()
  for (const file of files) body.append('files', file)
  for (const [key, value] of Object.entries(extra)) {
    if (value) body.append(key, value)
  }

  const send = () =>
    new Promise<LibraryFile[]>((resolve, reject) => {
      const xhr = new XMLHttpRequest()
      xhr.open('POST', '/api/v1/files')
      xhr.withCredentials = true
      xhr.setRequestHeader('X-CSRF-Token', csrfToken)
      xhr.upload.onprogress = (event) => {
        if (!onProgress) return
        if (event.lengthComputable && event.total > 0) {
          onProgress(Math.min(99, Math.round((event.loaded / event.total) * 100)))
        } else {
          onProgress(15)
        }
      }
      xhr.onload = () => {
        try {
          const payload = JSON.parse(xhr.responseText) as Envelope<LibraryFile[]>
          if (xhr.status === 403) {
            reject(Object.assign(new Error(payload.error?.message ?? 'Request failed'), { status: 403 }))
            return
          }
          if (xhr.status < 200 || xhr.status >= 300 || payload.error) {
            reject(new Error(payload.error?.message ?? 'Request failed'))
            return
          }
          onProgress?.(100)
          resolve(payload.data as LibraryFile[])
        } catch (err) {
          reject(err instanceof Error ? err : new Error('Could not upload files'))
        }
      }
      xhr.onerror = () => reject(new Error('Could not upload files'))
      xhr.send(body)
    })

  try {
    return await send()
  } catch (err) {
    if (err instanceof Error && 'status' in err && (err as { status?: number }).status === 403) {
      await ensureCsrf()
      return send()
    }
    throw err
  }
}

async function importWorkspace(file: File) {
  rejectOfflineUpload()
  if (!csrfToken) await ensureCsrf()
  const body = new FormData()
  body.append('file', file)
  const response = await fetch('/api/v1/import', {
    method: 'POST',
    credentials: 'include',
    headers: { 'X-CSRF-Token': csrfToken },
    body,
  })
  return parseEnvelope<{ imported: number }>(response)
}

export type RecommendationData = {
  next_actions: Task[]
  related: KnowledgeItem[]
  untagged: SearchHit[]
  notes: string[]
}

export type ApiToken = {
  id: string
  name: string
  created_at: string
  last_used_at: string | null
  expires_at?: string | null
  scopes?: string[]
  token?: string
}
