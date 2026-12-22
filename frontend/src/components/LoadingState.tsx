import { Spinner } from '@/components/stripe/views'

export function LoadingState({ label = 'Loading…' }: { label?: string }) {
  return <Spinner label={label} />
}
