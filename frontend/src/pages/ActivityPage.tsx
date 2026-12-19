import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type ActivityEvent } from '@/lib/api'
import { Card } from '@/components/ui/card'

function href(event: ActivityEvent) {
  if (!event.entity_id) return null
  if (event.entity_type === 'task') return `/tasks/${event.entity_id}`
  if (event.entity_type === 'file') return '/library'
  if (event.entity_type === 'knowledge') return `/knowledge/${event.entity_id}`
  return null
}

export function ActivityPage() {
  const [events, setEvents] = useState<ActivityEvent[]>([])

  useEffect(() => {
    void api.activity().then(setEvents)
  }, [])

  return (
    <div className="space-y-6">
      <div>
        <h1>Activity</h1>
        <p className="mt-1 text-sm">Recently created and uploaded items.</p>
      </div>
      <div className="space-y-3">
        {events.map((event) => {
          const to = href(event)
          return (
            <Card key={event.id}>
              {to ? (
                <Link to={to} className="font-medium">
                  {event.title}
                </Link>
              ) : (
                <p className="font-medium">{event.title}</p>
              )}
              <p className="mt-1 text-xs text-muted">
                {event.kind}, {event.entity_type}, {new Date(event.created_at).toLocaleString()}
              </p>
            </Card>
          )
        })}
      </div>
    </div>
  )
}
