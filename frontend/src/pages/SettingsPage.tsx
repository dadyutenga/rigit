import { useEffect, useState } from 'react'
import { api, downloadExport, type Analytics, type ApiToken, type Preferences, type StorageStatus, type Tag } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { applyTheme, readTheme, themes, type ThemeId } from '@/lib/theme'

export function SettingsPage() {
  const [theme, setTheme] = useState<ThemeId>(readTheme)
  const [tags, setTags] = useState<Tag[]>([])
  const [tokens, setTokens] = useState<ApiToken[]>([])
  const [tokenName, setTokenName] = useState('Browser extension')
  const [createdToken, setCreatedToken] = useState('')
  const [analytics, setAnalytics] = useState<Analytics | null>(null)
  const [storage, setStorage] = useState<StorageStatus | null>(null)
  const [importMessage, setImportMessage] = useState('')
  const [prefs, setPrefs] = useState<Preferences | null>(null)
  const [prefsMessage, setPrefsMessage] = useState('')
  const [calendarUrl, setCalendarUrl] = useState('')
  const [tokenScopes, setTokenScopes] = useState('read,capture:write')

  useEffect(() => {
    void api.listTags().then(setTags)
    void api.listTokens().then(setTokens)
    void api.analytics().then(setAnalytics)
    void api.storage().then(setStorage)
    void api.preferences().then(setPrefs)
  }, [])

  function chooseTheme(next: ThemeId) {
    applyTheme(next)
    setTheme(next)
  }

  async function createToken() {
    const token = await api.createToken(
      tokenName,
      tokenScopes.split(',').map((item) => item.trim()).filter(Boolean),
    )
    setCreatedToken(token.token ?? '')
    setTokens(await api.listTokens())
  }

  return (
    <div className="space-y-6">
      <div>
        <h1>Settings</h1>
        <p className="mt-1 text-sm">Appearance, tags, export, storage, calendar, and the browser extension.</p>
      </div>
      <Card className="space-y-3">
        <h2>Appearance</h2>
        <p className="text-sm text-muted">Desk is the quieter paper. Day is the brighter one.</p>
        <div className="flex flex-wrap gap-x-6 gap-y-4">
          {themes.map((item) => (
            <button
              key={item.id}
              type="button"
              aria-pressed={theme === item.id}
              className={`pb-1 text-left ${theme === item.id ? 'border-b-2 border-foreground' : 'border-b border-transparent'}`}
              onClick={() => chooseTheme(item.id)}
            >
              <span className="mb-2 flex gap-1" aria-hidden="true">
                <span className="h-4 w-4 border border-border" style={{ background: item.paper }} />
                <span className="h-4 w-4 border border-border" style={{ background: item.sheet }} />
                <span className="h-4 w-4 border border-border" style={{ background: item.ink }} />
              </span>
              <span className="text-sm">{item.name}</span>
            </button>
          ))}
        </div>
      </Card>
      <Card className="space-y-3">
        <h2>Notifications</h2>
        {prefs ? (
          <div className="space-y-3 text-sm">
            <label className="block space-y-1">
              <span>Timezone</span>
              <Input value={prefs.timezone} onChange={(event) => setPrefs({ ...prefs, timezone: event.target.value })} />
            </label>
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={prefs.reminder_emails_enabled}
                onChange={(event) => setPrefs({ ...prefs, reminder_emails_enabled: event.target.checked })}
              />
              Email reminders
            </label>
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={prefs.daily_digest_enabled}
                onChange={(event) => setPrefs({ ...prefs, daily_digest_enabled: event.target.checked })}
              />
              Daily digest
            </label>
            <label className="block space-y-1">
              <span>Digest time</span>
              <Input value={prefs.daily_digest_time} onChange={(event) => setPrefs({ ...prefs, daily_digest_time: event.target.value })} />
            </label>
            <label className="block space-y-1">
              <span>Landing page</span>
              <select
                className="w-full"
                value={prefs.landing_page}
                onChange={(event) => setPrefs({ ...prefs, landing_page: event.target.value })}
              >
                <option value="today">Today</option>
                <option value="dashboard">Dashboard</option>
              </select>
            </label>
            <div className="flex flex-wrap gap-2">
              <Button
                onClick={() =>
                  void api
                    .savePreferences(prefs)
                    .then((next) => {
                      setPrefs(next)
                      setPrefsMessage('Preferences saved.')
                    })
                    .catch((err: Error) => setPrefsMessage(err.message))
                }
              >
                Save notifications
              </Button>
              <Button variant="outline" onClick={() => void api.testDigest().then(() => setPrefsMessage('Test digest sent.')).catch((err: Error) => setPrefsMessage(err.message))}>
                Send test digest
              </Button>
            </div>
            {prefsMessage ? <p className="text-muted">{prefsMessage}</p> : null}
          </div>
        ) : (
          <p className="text-sm text-muted">Loading notification preferences…</p>
        )}
      </Card>
      <Card className="space-y-3">
        <h2>Calendar subscription</h2>
        <p className="text-sm text-muted">
          {prefs?.calendar_feed_configured ? 'A subscription link is active.' : 'No subscription link yet.'}
        </p>
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            onClick={() =>
              void api.rotateCalendarFeed().then((result) => {
                const url = `${window.location.origin}/api/v1/calendar.ics?token=${result.token}`
                setCalendarUrl(url)
                void navigator.clipboard.writeText(url)
                setPrefs((current) => (current ? { ...current, calendar_feed_configured: true } : current))
              })
            }
          >
            Copy calendar subscription URL
          </Button>
          <Button
            variant="outline"
            onClick={() =>
              void api.rotateCalendarFeed().then((result) => {
                setCalendarUrl(`${window.location.origin}/api/v1/calendar.ics?token=${result.token}`)
                setPrefs((current) => (current ? { ...current, calendar_feed_configured: true } : current))
              })
            }
          >
            Rotate link
          </Button>
          <Button
            variant="ghost"
            onClick={() =>
              void api.revokeCalendarFeed().then(() => {
                setCalendarUrl('')
                setPrefs((current) => (current ? { ...current, calendar_feed_configured: false } : current))
              })
            }
          >
            Revoke link
          </Button>
        </div>
        {calendarUrl ? <p className="break-all text-xs">{calendarUrl}</p> : null}
      </Card>
      <Card className="space-y-3">
        <h2>Export</h2>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" onClick={() => void downloadExport('json')}>
            Export JSON
          </Button>
          <Button variant="outline" onClick={() => void downloadExport('markdown')}>
            Export Markdown
          </Button>
          <a href="/api/v1/calendar.ics">
            <Button variant="outline">Download iCal</Button>
          </a>
        </div>
      </Card>
      <Card className="space-y-3">
        <h2>Import</h2>
        <p className="text-sm text-muted">Import Markdown, JSON, or a ZIP of Markdown notes.</p>
        <input
          type="file"
          accept=".md,.markdown,.txt,.json,.zip"
          onChange={(event) => {
            const file = event.target.files?.[0]
            if (!file) return
            void api.importWorkspace(file).then((result) => setImportMessage(`Imported ${result.imported} items`))
          }}
        />
        {importMessage ? <p className="text-sm text-muted">{importMessage}</p> : null}
      </Card>
      <Card className="space-y-3">
        <h2>Storage</h2>
        {storage ? (
          <dl className="grid gap-2 text-sm sm:grid-cols-[10rem_1fr]">
            <dt className="text-muted">Backend</dt>
            <dd>{storage.backend === 'r2' ? 'Cloudflare R2' : 'Local disk'}</dd>
            {storage.backend === 'r2' ? (
              <>
                <dt className="text-muted">Bucket</dt>
                <dd>{storage.bucket}</dd>
                <dt className="text-muted">Endpoint</dt>
                <dd className="break-all">{storage.endpoint}</dd>
                <dt className="text-muted">Region</dt>
                <dd>{storage.region || 'auto'}</dd>
                <dt className="text-muted">Access key</dt>
                <dd>{storage.access_key_hint || 'Not set'}</dd>
                <dt className="text-muted">Secret key</dt>
                <dd>{storage.secret_configured ? 'Configured' : 'Not set'}</dd>
              </>
            ) : (
              <>
                <dt className="text-muted">Path</dt>
                <dd className="break-all">{storage.path}</dd>
              </>
            )}
            <dt className="text-muted">Quota</dt>
            <dd>{(storage.quota_bytes / (1024 * 1024 * 1024)).toFixed(1)} GB</dd>
            <dt className="text-muted">Connection</dt>
            <dd>{storage.reachable ? 'Reachable' : 'Unreachable'}</dd>
          </dl>
        ) : (
          <p className="text-sm text-muted">Loading storage configuration…</p>
        )}
        {analytics ? (
          <div className="space-y-2 text-sm">
            <p>
              {analytics.file_count} files, {(analytics.total_bytes / (1024 * 1024)).toFixed(1)} MB
            </p>
            <ul className="space-y-1 text-muted">
              {analytics.by_extension.map((row) => (
                <li key={row.extension || 'none'}>
                  {row.extension || 'unknown'}, {row.count}, {(row.size_bytes / 1024).toFixed(1)} KB
                </li>
              ))}
            </ul>
          </div>
        ) : (
          <p className="text-sm text-muted">No files stored yet.</p>
        )}
      </Card>
      <Card className="space-y-3">
        <h2>Browser extension tokens</h2>
        <p className="text-sm text-muted">Create a token, then paste it into the RigIT extension options. The raw token is shown only once.</p>
        <div className="flex gap-2">
          <Input value={tokenName} onChange={(event) => setTokenName(event.target.value)} />
          <Input value={tokenScopes} onChange={(event) => setTokenScopes(event.target.value)} aria-label="Token scopes" />
          <Button onClick={() => void createToken()}>Create token</Button>
        </div>
        {createdToken ? <p className="break-all rounded-md border border-border p-3 text-xs">{createdToken}</p> : null}
        <ul className="space-y-2 text-sm">
          {tokens.map((token) => (
            <li key={token.id} className="flex items-center justify-between">
              <span>
                {token.name}
                {token.scopes?.length ? ` · ${token.scopes.join(', ')}` : ''}
                {token.expires_at ? ` · expires ${token.expires_at.slice(0, 10)}` : ''}
              </span>
              <Button size="sm" variant="ghost" onClick={() => void api.deleteToken(token.id).then(() => api.listTokens().then(setTokens))}>
                Revoke
              </Button>
            </li>
          ))}
        </ul>
      </Card>
      <Card>
        <h2>Tags</h2>
        <ul className="mt-3 space-y-2 text-sm">
          {tags.map((tag) => (
            <li key={tag.id} className="flex items-center justify-between">
              <span>{tag.name}</span>
              <Button size="sm" variant="ghost" onClick={() => void api.deleteTag(tag.id).then(() => api.listTags().then(setTags))}>
                Delete
              </Button>
            </li>
          ))}
        </ul>
      </Card>
    </div>
  )
}
