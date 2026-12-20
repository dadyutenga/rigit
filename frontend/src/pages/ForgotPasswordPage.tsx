import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { api } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function ForgotPasswordPage() {
  const [email, setEmail] = useState('')
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [pending, setPending] = useState(false)

  async function onSubmit(event: FormEvent) {
    event.preventDefault()
    setError('')
    setMessage('')
    setPending(true)
    try {
      const result = await api.forgotPassword(email)
      setMessage(result.message)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not send the reset email.')
    } finally {
      setPending(false)
    }
  }

  return (
    <div className="min-h-screen bg-background px-6 py-16 md:px-16">
      <div className="max-w-md">
        <p className="font-serif text-3xl tracking-tight">RigIT</p>
        <h1 className="mt-10">Reset the password</h1>
        <p className="mt-3 max-w-sm text-muted">
          Enter the owner email. If it matches this desk, a reset link will be sent.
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
          {error ? <p className="text-sm text-danger">{error}</p> : null}
          {message ? <p className="text-sm text-muted">{message}</p> : null}
          <Button type="submit" disabled={pending}>
            {pending ? 'Sending…' : 'Send reset link'}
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
