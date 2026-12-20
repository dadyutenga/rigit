import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '@/lib/api'
import { PasswordField } from '@/components/PasswordField'
import { Button } from '@/components/ui/button'

export function ResetPasswordPage() {
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const token = params.get('token') ?? ''
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function onSubmit(event: FormEvent) {
    event.preventDefault()
    setError('')
    if (!token) {
      setError('This reset link is missing its token.')
      return
    }
    if (password !== confirm) {
      setError('The two passwords do not match.')
      return
    }
    setPending(true)
    try {
      await api.resetPassword(token, password)
      navigate('/login', { replace: true })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not reset the password.')
    } finally {
      setPending(false)
    }
  }

  return (
    <div className="min-h-screen bg-background px-6 py-16 md:px-16">
      <div className="max-w-md">
        <p className="font-serif text-3xl tracking-tight">RigIT</p>
        <h1 className="mt-10">Choose a new password</h1>
        <p className="mt-3 max-w-sm text-muted">Use at least 10 characters.</p>
        <form className="mt-8 space-y-5" onSubmit={onSubmit}>
          <PasswordField
            id="password"
            label="New password"
            value={password}
            onChange={setPassword}
            autoComplete="new-password"
            minLength={10}
            required
          />
          <PasswordField
            id="confirm"
            label="Confirm password"
            value={confirm}
            onChange={setConfirm}
            autoComplete="new-password"
            minLength={10}
            required
          />
          {error ? <p className="text-sm text-danger">{error}</p> : null}
          <Button type="submit" disabled={pending || !token}>
            {pending ? 'Saving…' : 'Save password'}
          </Button>
        </form>
        <p className="mt-6 text-sm">
          <Link to="/login" className="text-muted underline-offset-4 hover:text-foreground hover:underline">
            Back to sign in
          </Link>
        </p>
      </div>
    </div>
  )
}
