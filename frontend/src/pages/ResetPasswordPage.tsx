import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '@/lib/api'
import { PasswordField } from '@/components/PasswordField'
import { SignInView } from '@/components/stripe/views'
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
    <SignInView title="Choose a new password" description="Use at least 10 characters.">
      <form className="space-y-4" onSubmit={onSubmit}>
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
        <Button type="submit" className="w-full" disabled={pending || !token}>
          {pending ? 'Saving…' : 'Save password'}
        </Button>
      </form>
      <p className="mt-4 text-sm">
        <Link to="/login">Back to sign in</Link>
      </p>
    </SignInView>
  )
}
