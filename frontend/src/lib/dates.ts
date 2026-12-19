export function todayISO() {
  const now = new Date()
  const offset = now.getTimezoneOffset() * 60000
  return new Date(now.getTime() - offset).toISOString().slice(0, 10)
}

export function formatDate(value?: string | null) {
  if (!value) return ''
  return new Date(`${value}T00:00:00`).toLocaleDateString()
}
