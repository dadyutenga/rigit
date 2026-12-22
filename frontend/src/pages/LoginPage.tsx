import { useState, type FormEvent } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { useAuth } from '@/auth/AuthProvider'
import { PasswordField } from '@/components/PasswordField'
import { SignInView } from '@/components/stripe/views'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function LoginPage() {
  const { user, needsSetup, login, setup } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [setupToken, setSetupToken] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  if (user) {
    return <Navigate to="/today" replace />
  }

  async function onSubmit(event: FormEvent) {
    event.preventDefault()
    setError('')
    if (needsSetup && password !== confirm) {
      setError('The two passwords do not match.')
      return
    }
    setPending(true)
    try {
      if (needsSetup) {
        await setup(email, password, setupToken)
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
    <SignInView
      title={needsSetup ? 'Create the owner account' : 'Sign in to RigIT'}
      description={
        needsSetup
          ? 'This copy is private. Enter the owner email and a password of at least 10 characters.'
          : 'A private place to write things down and find them again.'
      }
    >
        <form className="space-y-4" onSubmit={onSubmit}>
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
          <PasswordField
            id="password"
            label="Password"
            value={password}
            onChange={setPassword}
            autoComplete={needsSetup ? 'new-password' : 'current-password'}
            minLength={needsSetup ? 10 : 1}
            required
          />
          {needsSetup ? (
            <div className="space-y-1">
              <Label htmlFor="setup-token">Setup token</Label>
              <Input
                id="setup-token"
                value={setupToken}
                onChange={(event) => setSetupToken(event.target.value)}
                autoComplete="off"
                required
              />
              <p className="text-xs text-muted">Use the setup token printed in the server log, or the SETUP_TOKEN value.</p>
            </div>
          ) : null}
          {needsSetup ? (
            <PasswordField
              id="confirm"
              label="Confirm password"
              value={confirm}
              onChange={setConfirm}
              autoComplete="new-password"
              minLength={10}
              required
            />
          ) : (
            <p className="text-sm">
              <Link to="/forgot">Forgot password</Link>
            </p>
          )}
          {error ? <p className="text-sm text-danger">{error}</p> : null}
          <Button type="submit" className="w-full" disabled={pending}>
            {pending ? 'Opening…' : needsSetup ? 'Create account' : 'Sign in'}
          </Button>
        </form>
    </SignInView>
  )
}
