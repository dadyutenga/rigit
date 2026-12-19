import { useState, type FormEvent } from 'react'
import { Navigate } from 'react-router-dom'
import { useAuth } from '@/auth/AuthProvider'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function LoginPage() {
  const { user, needsSetup, login, setup } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  if (user) {
    return <Navigate to="/" replace />
  }

  async function onSubmit(event: FormEvent) {
    event.preventDefault()
    setError('')
    setPending(true)
    try {
      if (needsSetup) {
        await setup(email, password)
      } else {
        await login(email, password)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not sign in. Check the email and password, then try again.')
    } finally {
      setPending(false)
    }
  }

  return (
    <div className="min-h-screen bg-background px-6 py-16 md:px-16">
      <div className="max-w-md">
        <p className="font-serif text-3xl tracking-tight">RigIT</p>
        <h1 className="mt-10">
          {needsSetup ? 'Make this desk yours' : 'Open the desk'}
        </h1>
        <p className="mt-3 max-w-sm text-muted">
          {needsSetup
            ? 'This copy is private. The first account is the owner.'
            : 'A private place to write things down and find them again.'}
        </p>
        <form className="mt-8 space-y-5" onSubmit={onSubmit}>
          <div className="space-y-1">
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              autoComplete="username"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              required
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="password">Password</Label>
            <Input
              id="password"
              type="password"
              autoComplete={needsSetup ? 'new-password' : 'current-password'}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              minLength={needsSetup ? 10 : 1}
              required
            />
          </div>
          {error ? <p className="text-sm text-danger">{error}</p> : null}
          <Button type="submit" disabled={pending}>
            {pending ? 'Opening…' : needsSetup ? 'Create account' : 'Sign in'}
          </Button>
        </form>
      </div>
    </div>
  )
}
