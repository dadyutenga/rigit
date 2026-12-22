import { useEffect, useState } from 'react'
import { Link, Navigate, Route, Routes } from 'react-router-dom'
import { api } from '@/lib/api'
import { AuthProvider, useAuth } from '@/auth/AuthProvider'
import { AppLayout } from '@/layouts/AppLayout'
import { ActivityPage } from '@/pages/ActivityPage'
import { ArchivePage } from '@/pages/ArchivePage'
import { CalendarPage } from '@/pages/CalendarPage'
import { DashboardPage } from '@/pages/DashboardPage'
import { TodayPage } from '@/pages/TodayPage'
import { GoalsPage } from '@/pages/GoalsPage'
import { JournalPage } from '@/pages/JournalPage'
import { KnowledgeEditorPage } from '@/pages/KnowledgeEditorPage'
import { KnowledgePage } from '@/pages/KnowledgePage'
import { LibraryPage } from '@/pages/LibraryPage'
import { ForgotPasswordPage } from '@/pages/ForgotPasswordPage'
import { LoginPage } from '@/pages/LoginPage'
import { ResetPasswordPage } from '@/pages/ResetPasswordPage'
import { MediaPage } from '@/pages/MediaPage'
import { ProjectDetailPage } from '@/pages/ProjectDetailPage'
import { ProjectsPage } from '@/pages/ProjectsPage'
import { ReadingPage } from '@/pages/ReadingPage'
import { SearchPage } from '@/pages/SearchPage'
import { SettingsPage } from '@/pages/SettingsPage'
import { TaskDetailPage } from '@/pages/TaskDetailPage'
import { TasksPage } from '@/pages/TasksPage'
import { TemplatesPage } from '@/pages/TemplatesPage'
import { TrashPage } from '@/pages/TrashPage'
import { LoadingState } from '@/components/LoadingState'

function NotFoundPage() {
  return (
    <div className="space-y-3">
      <h1>Page not found</h1>
      <p className="text-sm text-muted">That address is not part of RigIT.</p>
      <Link to="/today">Back to Today</Link>
    </div>
  )
}

function ProtectedApp() {
  const { user, loading } = useAuth()
  const [landing, setLanding] = useState<'today' | 'dashboard' | null>(null)

  useEffect(() => {
    if (!user) return
    void api.preferences().then((prefs) => setLanding(prefs.landing_page === 'dashboard' ? 'dashboard' : 'today')).catch(() => setLanding('today'))
  }, [user])

  if (loading || (user && landing == null)) {
    return (
      <div className="flex min-h-dvh items-center justify-center">
        <LoadingState label="Loading RigIT…" />
      </div>
    )
  }

  if (!user) {
    return <Navigate to="/login" replace />
  }

  return <AppLayout landing={landing ?? 'today'} />
}

function LandingRoute() {
  const [landing, setLanding] = useState<'today' | 'dashboard' | null>(null)
  useEffect(() => {
    void api.preferences().then((prefs) => setLanding(prefs.landing_page === 'dashboard' ? 'dashboard' : 'today')).catch(() => setLanding('today'))
  }, [])
  if (landing == null) return <LoadingState label="Loading…" />
  return landing === 'dashboard' ? <DashboardPage /> : <TodayPage />
}

function LoginRoute() {
  const { loading } = useAuth()
  if (loading) {
    return (
      <div className="flex min-h-dvh items-center justify-center">
        <LoadingState label="Loading RigIT…" />
      </div>
    )
  }
  return <LoginPage />
}

export default function App() {
  return (
    <AuthProvider>
      <Routes>
        <Route path="/login" element={<LoginRoute />} />
        <Route path="/forgot" element={<ForgotPasswordPage />} />
        <Route path="/reset" element={<ResetPasswordPage />} />
        <Route element={<ProtectedApp />}>
          <Route path="/" element={<LandingRoute />} />
          <Route path="/today" element={<TodayPage />} />
          <Route path="/dashboard" element={<DashboardPage />} />
          <Route path="/tasks" element={<TasksPage />} />
          <Route path="/tasks/:id" element={<TaskDetailPage />} />
          <Route path="/knowledge" element={<KnowledgePage />} />
          <Route path="/knowledge/:id" element={<KnowledgeEditorPage />} />
          <Route path="/library" element={<LibraryPage />} />
          <Route path="/media" element={<MediaPage />} />
          <Route path="/projects" element={<ProjectsPage />} />
          <Route path="/projects/:id" element={<ProjectDetailPage />} />
          <Route path="/calendar" element={<CalendarPage />} />
          <Route path="/journal" element={<JournalPage />} />
          <Route path="/reading" element={<ReadingPage />} />
          <Route path="/goals" element={<GoalsPage />} />
          <Route path="/templates" element={<TemplatesPage />} />
          <Route path="/activity" element={<ActivityPage />} />
          <Route path="/trash" element={<TrashPage />} />
          <Route path="/archive" element={<ArchivePage />} />
          <Route path="/search" element={<SearchPage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </AuthProvider>
  )
}
