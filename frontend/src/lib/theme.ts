export const themes = [
  { id: 'light', name: 'Light', paper: '#f6f8fa', sheet: '#ffffff', ink: '#0a2540' },
  { id: 'dark', name: 'Dark', paper: '#0a2540', sheet: '#0f2d4a', ink: '#f6f9fc' },
] as const

export type ThemeId = (typeof themes)[number]['id']

const themeIds = new Set<string>(themes.map((theme) => theme.id))

export function readTheme(): ThemeId {
  const stored = localStorage.getItem('rigit-theme')
  if (stored === 'dark' || stored === 'dusk' || stored === 'night') return 'dark'
  if (stored && themeIds.has(stored)) return stored as ThemeId
  return 'light'
}

export function applyTheme(id: ThemeId) {
  const theme = themes.find((item) => item.id === id) ?? themes[0]
  document.documentElement.dataset.theme = theme.id
  document.documentElement.classList.toggle('dark', theme.id === 'dark')
  localStorage.setItem('rigit-theme', theme.id)
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', theme.paper)
}
