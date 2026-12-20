export const themes = [
  { id: 'desk', name: 'Desk', paper: '#c8d2cb', sheet: '#dbe3de', ink: '#1a2420' },
  { id: 'day', name: 'Day', paper: '#e4ebe6', sheet: '#f4f7f5', ink: '#1c2824' },
  { id: 'lamp', name: 'Lamp', paper: '#cfc4b6', sheet: '#ddd4c8', ink: '#241e18' },
  { id: 'slate', name: 'Slate', paper: '#bcc6cc', sheet: '#cdd5da', ink: '#1a2226' },
  { id: 'dusk', name: 'Dusk', paper: '#24302b', sheet: '#2d3a34', ink: '#d7e0db' },
  { id: 'night', name: 'Night', paper: '#161e1b', sheet: '#1e2824', ink: '#d5ddd8' },
] as const

export type ThemeId = (typeof themes)[number]['id']

const themeIds = new Set<string>(themes.map((theme) => theme.id))

export function readTheme(): ThemeId {
  const stored = localStorage.getItem('rigit-theme')
  if (stored === 'light') return 'desk'
  if (stored === 'dark') return 'night'
  if (stored && themeIds.has(stored)) return stored as ThemeId
  return 'desk'
}

export function applyTheme(id: ThemeId) {
  const theme = themes.find((item) => item.id === id) ?? themes[0]
  document.documentElement.dataset.theme = theme.id
  document.documentElement.classList.toggle('dark', theme.id === 'dusk' || theme.id === 'night')
  localStorage.setItem('rigit-theme', theme.id)
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', theme.paper)
}
