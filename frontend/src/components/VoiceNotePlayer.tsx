import { useEffect, useState, useSyncExternalStore } from 'react'
import { Pause, Play } from 'lucide-react'
import type { VoiceClip } from '@/lib/api'
import { Button } from '@/components/ui/button'

type VoiceNotePlayerProps = {
  clip: VoiceClip
  onDelete?: () => void
}

type PlayerSnapshot = {
  clipId: string
  paused: boolean
  currentTime: number
  duration: number
}

const listeners = new Set<() => void>()
let sharedAudio: HTMLAudioElement | null = null
let pendingSeek: { clipId: string; time: number } | null = null
let snapshot: PlayerSnapshot = { clipId: '', paused: true, currentTime: 0, duration: 0 }

function clipIdFromSrc(src: string) {
  const match = src.match(/\/api\/v1\/files\/([^/?#]+)\/preview/)
  if (!match?.[1]) return ''
  try {
    return decodeURIComponent(match[1])
  } catch {
    return match[1]
  }
}

function publish() {
  if (!sharedAudio) return
  const next: PlayerSnapshot = {
    clipId: clipIdFromSrc(sharedAudio.src),
    paused: sharedAudio.paused,
    currentTime: Math.round(sharedAudio.currentTime * 10) / 10,
    duration: Number.isFinite(sharedAudio.duration) ? sharedAudio.duration : 0,
  }
  if (
    next.clipId === snapshot.clipId &&
    next.paused === snapshot.paused &&
    next.currentTime === snapshot.currentTime &&
    next.duration === snapshot.duration
  ) {
    return
  }
  snapshot = next
  for (const listener of listeners) listener()
}

function ensureAudio() {
  if (sharedAudio) return sharedAudio
  const audio = new Audio()
  audio.preload = 'none'
  audio.addEventListener('play', publish)
  audio.addEventListener('pause', publish)
  audio.addEventListener('timeupdate', publish)
  audio.addEventListener('ended', publish)
  audio.addEventListener('durationchange', publish)
  audio.addEventListener('loadedmetadata', () => {
    if (pendingSeek && clipIdFromSrc(audio.src) === pendingSeek.clipId) {
      audio.currentTime = pendingSeek.time
      pendingSeek = null
    }
    publish()
  })
  sharedAudio = audio
  return audio
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

function getSnapshot() {
  return snapshot
}

function formatClock(totalSeconds: number) {
  const whole = Number.isFinite(totalSeconds) ? Math.max(0, Math.floor(totalSeconds)) : 0
  const minutes = Math.floor(whole / 60)
  const seconds = whole % 60
  return `${minutes}:${seconds.toString().padStart(2, '0')}`
}

function clipSrc(id: string) {
  return `/api/v1/files/${id}/preview`
}

export function VoiceNotePlayer({ clip, onDelete }: VoiceNotePlayerProps) {
  const playback = useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
  const [error, setError] = useState('')
  const active = playback.clipId === clip.id
  const playing = active && !playback.paused
  const current = active ? playback.currentTime : 0
  const known = active && playback.duration > 0 ? playback.duration : (clip.duration_seconds ?? 0)

  useEffect(() => {
    return () => {
      if (!sharedAudio) return
      if (clipIdFromSrc(sharedAudio.src) !== clip.id) return
      sharedAudio.pause()
    }
  }, [clip.id])

  async function toggle() {
    const audio = ensureAudio()
    if (clipIdFromSrc(audio.src) !== clip.id) {
      pendingSeek = null
      audio.src = clipSrc(clip.id)
      audio.currentTime = 0
    } else if (!audio.paused) {
      audio.pause()
      return
    } else if (audio.ended) {
      audio.currentTime = 0
    }
    try {
      await audio.play()
      setError('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not play this recording.')
    }
  }

  function seek(value: number) {
    const audio = ensureAudio()
    pendingSeek = { clipId: clip.id, time: value }
    if (clipIdFromSrc(audio.src) !== clip.id) {
      audio.src = clipSrc(clip.id)
      return
    }
    audio.currentTime = value
    pendingSeek = null
    publish()
  }

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        size="sm"
        variant="ghost"
        className="size-8 px-0"
        aria-label={playing ? `Pause ${clip.name}` : `Play ${clip.name}`}
        onClick={() => void toggle()}
      >
        {playing ? <Pause size={16} aria-hidden="true" /> : <Play size={16} aria-hidden="true" />}
      </Button>
      <span className="max-w-40 truncate text-sm">{clip.name}</span>
      <input
        type="range"
        className="h-5 w-36 max-w-full accent-foreground"
        min={0}
        max={known > 0 ? known : 1}
        step={0.1}
        value={Math.min(current, known > 0 ? known : 0)}
        disabled={known <= 0}
        onChange={(event) => seek(Number(event.target.value))}
        aria-label={`Seek ${clip.name}`}
        aria-valuetext={formatClock(current)}
      />
      <span className="tabular-nums text-sm text-muted">
        {formatClock(current)} / {formatClock(known)}
      </span>
      {onDelete ? (
        <Button type="button" size="sm" variant="ghost" onClick={onDelete}>
          Delete
        </Button>
      ) : null}
      {error ? (
        <p className="text-sm text-pretty text-danger" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  )
}
