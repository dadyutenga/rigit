import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App.tsx'
import { flushOfflineQueue } from './lib/api'
import './index.css'

const storedTheme = localStorage.getItem('rigit-theme')
if (storedTheme === 'dark') {
  document.documentElement.classList.add('dark')
} else {
  localStorage.setItem('rigit-theme', 'light')
}

if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    void navigator.serviceWorker.register('/sw.js')
  })
}

if (navigator.onLine) {
  void flushOfflineQueue().catch(() => undefined)
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </StrictMode>,
)
