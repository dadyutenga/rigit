import { useCallback, useEffect, useRef, useState } from 'react'
import { Mic } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const MAX_MS = 900_000
const MIN_MS = 400
const RECORDER_TYPES = ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4', 'audio/ogg'] as const

type Phase = 'idle' | 'requesting' | 'recording' | 'uploading' | 'error'
type StopIntent = 'send' | 'cancel' | 'cap' | 'unmount'

type VoiceRecorderProps = {
  onSend: (file: File, durationSeconds: number) => Promise<void>
}

function formatClock(totalSeconds: number) {
  const whole = Number.isFinite(totalSeconds) ? Math.max(0, Math.floor(totalSeconds)) : 0
  const minutes = Math.floor(whole / 60)
  const seconds = whole % 60
  return `${minutes}:${seconds.toString().padStart(2, '0')}`
}

function supportedRecorderType() {
  if (typeof MediaRecorder === 'undefined') return ''
  return RECORDER_TYPES.find((type) => MediaRecorder.isTypeSupported(type)) ?? ''
}

// The file service treats .webm as video. Voice notes use .weba for WebM audio.
function extensionForMime(mime: string) {
  const base = mime.split(';')[0]?.trim().toLowerCase() ?? ''
  if (base === 'audio/mp4') return 'm4a'
  if (base === 'audio/ogg') return 'ogg'
  return 'weba'
}

function recordingErrorMessage(err: unknown) {
  const name = err instanceof DOMException || err instanceof Error ? err.name : ''
  if (name === 'NotAllowedError' || name === 'PermissionDeniedError') return 'Microphone permission was denied.'
  if (name === 'NotFoundError' || name === 'DevicesNotFoundError') return 'No microphone was found.'
  if (name === 'NotReadableError' || name === 'TrackStartError') return 'The microphone is unavailable.'
  if (name === 'QuotaExceededError') return 'Recording storage quota was exceeded.'
  if (name === 'NotSupportedError' || name === 'SecurityError' || name === 'OverconstrainedError') {
    return 'This browser cannot record voice notes.'
  }
  if (err instanceof Error && err.message) return err.message
  return 'Could not record a voice note.'
}

export function VoiceRecorder({ onSend }: VoiceRecorderProps) {
  const [phase, setPhase] = useState<Phase>('idle')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [elapsed, setElapsed] = useState(0)
  const [retryReady, setRetryReady] = useState(false)
  const [pageVisible, setPageVisible] = useState(true)
  const [onScreen, setOnScreen] = useState(true)

  const onSendRef = useRef(onSend)
  onSendRef.current = onSend
  const phaseRef = useRef(phase)
  phaseRef.current = phase
  const aliveRef = useRef(true)
  const startingRef = useRef(false)
  const sendingRef = useRef(false)
  const finishingRef = useRef(false)
  const cancelStartRef = useRef(false)
  const intentRef = useRef<StopIntent>('cancel')
  const streamRef = useRef<MediaStream | null>(null)
  const recorderRef = useRef<MediaRecorder | null>(null)
  const chunksRef = useRef<Blob[]>([])
  const mimeRef = useRef('')
  const startedAtRef = useRef(0)
  const elapsedShownRef = useRef(0)
  const heldFileRef = useRef<File | null>(null)
  const heldDurationRef = useRef(1)
  const rafRef = useRef(0)
  const capTimerRef = useRef(0)
  const meteringRef = useRef(false)
  const audioContextRef = useRef<AudioContext | null>(null)
  const analyserRef = useRef<AnalyserNode | null>(null)
  const binsRef = useRef<Uint8Array<ArrayBuffer> | null>(null)
  const meterRef = useRef<HTMLSpanElement>(null)
  const barRef = useRef<HTMLDivElement>(null)
  const failedRef = useRef(false)
  const bindMeter = useCallback((node: HTMLSpanElement | null) => {
    meterRef.current = node
    if (node && node.style.transform === '') node.style.transform = 'scaleX(0)'
  }, [])

  function stopTracks() {
    const stream = streamRef.current
    streamRef.current = null
    stream?.getTracks().forEach((track) => track.stop())
  }

  function releaseMeter() {
    meteringRef.current = false
    if (rafRef.current) {
      cancelAnimationFrame(rafRef.current)
      rafRef.current = 0
    }
    if (capTimerRef.current) {
      window.clearTimeout(capTimerRef.current)
      capTimerRef.current = 0
    }
    analyserRef.current = null
    binsRef.current = null
    if (meterRef.current) meterRef.current.style.transform = 'scaleX(0)'
    const context = audioContextRef.current
    audioContextRef.current = null
    if (context && context.state !== 'closed') void context.close()
  }

  function resetHeld() {
    heldFileRef.current = null
    chunksRef.current = []
    setRetryReady(false)
    setNotice('')
    setElapsed(0)
    elapsedShownRef.current = 0
  }

  async function uploadHeld() {
    const file = heldFileRef.current
    if (!file || sendingRef.current) return
    sendingRef.current = true
    setPhase('uploading')
    setError('')
    try {
      await onSendRef.current(file, heldDurationRef.current)
      heldFileRef.current = null
      if (!aliveRef.current) return
      resetHeld()
      setError('')
      setPhase('idle')
    } catch (err) {
      if (!aliveRef.current) return
      setRetryReady(true)
      setError(err instanceof Error ? err.message : 'Could not upload voice note')
      setPhase('error')
    } finally {
      sendingRef.current = false
      finishingRef.current = false
    }
  }

  function finishRecording(intent: Exclude<StopIntent, 'unmount'>) {
    if (finishingRef.current) return
    const recorder = recorderRef.current
    if (!recorder || recorder.state === 'inactive') return
    finishingRef.current = true
    intentRef.current = intent
    try {
      recorder.stop()
    } catch {
      finishingRef.current = false
      stopTracks()
      releaseMeter()
      setError('Could not record a voice note.')
      setPhase('error')
    }
  }

  function sample() {
    if (!meteringRef.current) return
    const elapsedMs = performance.now() - startedAtRef.current
    if (elapsedMs >= MAX_MS) {
      finishRecording('cap')
      return
    }
    const shown = Math.floor(elapsedMs / 1000)
    if (shown !== elapsedShownRef.current) {
      elapsedShownRef.current = shown
      setElapsed(shown)
    }
    const meter = meterRef.current
    const analyser = analyserRef.current
    const bins = binsRef.current
    if (meter && analyser && bins) {
      analyser.getByteTimeDomainData(bins)
      let sum = 0
      for (let index = 0; index < bins.length; index += 1) {
        const sampleValue = (bins[index] - 128) / 128
        sum += sampleValue * sampleValue
      }
      const level = Math.min(1, Math.sqrt(sum / bins.length) * 4)
      meter.style.transform = `scaleX(${level.toFixed(3)})`
    }
    if (!meteringRef.current) return
    rafRef.current = requestAnimationFrame(sample)
  }

  function onRecorderStop() {
    const intent = intentRef.current
    const elapsedMs = intent === 'cap' ? MAX_MS : Math.max(0, performance.now() - startedAtRef.current)
    const mime = mimeRef.current || 'audio/webm'
    const base = mime.split(';')[0]?.trim() || 'audio/webm'
    const chunks = chunksRef.current
    chunksRef.current = []
    recorderRef.current = null
    stopTracks()
    releaseMeter()
    finishingRef.current = false
    if (failedRef.current) {
      failedRef.current = false
      heldFileRef.current = null
      return
    }
    if (!aliveRef.current || intent === 'unmount' || intent === 'cancel') {
      heldFileRef.current = null
      if (aliveRef.current && intent === 'cancel') {
        resetHeld()
        setError('')
        setPhase('idle')
      }
      return
    }
    const blob = new Blob(chunks, { type: base })
    if (blob.size === 0 || elapsedMs < MIN_MS) {
      heldFileRef.current = null
      setRetryReady(false)
      setNotice('')
      setElapsed(0)
      elapsedShownRef.current = 0
      setError(blob.size === 0 && elapsedMs >= MIN_MS ? 'Nothing was recorded.' : 'Recording was too short.')
      setPhase('error')
      return
    }
    const ext = extensionForMime(base)
    const file = new File([blob], `voice-note.${ext}`, { type: base })
    const durationSeconds = Math.max(1, Math.round(elapsedMs / 1000))
    heldFileRef.current = file
    heldDurationRef.current = durationSeconds
    const shown = Math.min(900, durationSeconds)
    elapsedShownRef.current = shown
    setElapsed(shown)
    if (intent === 'send') {
      void uploadHeld()
      return
    }
    setNotice('Reached 15:00.')
    setRetryReady(true)
    setPhase('recording')
  }

  async function start() {
    if (startingRef.current || sendingRef.current || heldFileRef.current) return
    const current = phaseRef.current
    if (current === 'requesting' || current === 'recording' || current === 'uploading') return
    if (!window.isSecureContext) {
      setError('Voice notes need a secure connection.')
      setPhase('error')
      return
    }
    if (!navigator.mediaDevices?.getUserMedia) {
      setError('This browser cannot record voice notes.')
      setPhase('error')
      return
    }
    const mime = supportedRecorderType()
    if (!mime) {
      setError('This browser cannot record voice notes.')
      setPhase('error')
      return
    }

    startingRef.current = true
    cancelStartRef.current = false
    failedRef.current = false
    intentRef.current = 'send'
    setError('')
    setNotice('')
    setPhase('requesting')
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        audio: { echoCancellation: true, noiseSuppression: true },
      })
      if (!aliveRef.current || cancelStartRef.current) {
        stream.getTracks().forEach((track) => track.stop())
        if (aliveRef.current) setPhase('idle')
        return
      }
      streamRef.current = stream
      const recorder = new MediaRecorder(stream, { mimeType: mime })
      recorderRef.current = recorder
      chunksRef.current = []
      mimeRef.current = recorder.mimeType || mime
      recorder.ondataavailable = (event) => {
        if (event.data.size > 0) chunksRef.current.push(event.data)
      }
      recorder.onerror = (event) => {
        failedRef.current = true
        intentRef.current = 'cancel'
        heldFileRef.current = null
        chunksRef.current = []
        const failure = 'error' in event ? event.error : null
        if (aliveRef.current) {
          setRetryReady(false)
          setNotice('')
          setError(recordingErrorMessage(failure))
          setPhase('error')
        }
        if (recorder.state !== 'inactive') {
          try {
            recorder.stop()
          } catch {
            stopTracks()
            releaseMeter()
          }
        } else {
          stopTracks()
          releaseMeter()
        }
      }
      recorder.onstop = () => onRecorderStop()
      recorder.start(250)

      const context = new AudioContext()
      audioContextRef.current = context
      void context.resume()
      const source = context.createMediaStreamSource(stream)
      const analyser = context.createAnalyser()
      analyser.fftSize = 256
      analyser.smoothingTimeConstant = 0.75
      source.connect(analyser)
      analyserRef.current = analyser
      binsRef.current = new Uint8Array(new ArrayBuffer(analyser.fftSize))

      startedAtRef.current = performance.now()
      elapsedShownRef.current = 0
      setElapsed(0)
      setRetryReady(false)
      setPhase('recording')
      meteringRef.current = true
      rafRef.current = requestAnimationFrame(sample)
      capTimerRef.current = window.setTimeout(() => finishRecording('cap'), MAX_MS)
    } catch (err) {
      failedRef.current = true
      intentRef.current = 'cancel'
      const recorder = recorderRef.current
      if (recorder && recorder.state !== 'inactive') {
        try {
          recorder.stop()
        } catch {
          // Tracks are released below.
        }
      }
      stopTracks()
      releaseMeter()
      if (!aliveRef.current) return
      setRetryReady(false)
      setNotice('')
      setError(recordingErrorMessage(err))
      setPhase('error')
    } finally {
      startingRef.current = false
    }
  }

  function cancel() {
    if (phaseRef.current === 'uploading' || sendingRef.current) return
    cancelStartRef.current = true
    if (recorderRef.current && recorderRef.current.state !== 'inactive') {
      finishRecording('cancel')
      return
    }
    stopTracks()
    releaseMeter()
    resetHeld()
    setError('')
    setPhase('idle')
  }

  function send() {
    if (phaseRef.current === 'uploading' || sendingRef.current) return
    if (heldFileRef.current) {
      void uploadHeld()
      return
    }
    if (recorderRef.current && recorderRef.current.state !== 'inactive') finishRecording('send')
  }

  useEffect(() => {
    aliveRef.current = true
    return () => {
      aliveRef.current = false
      intentRef.current = 'unmount'
      cancelStartRef.current = true
      const recorder = recorderRef.current
      recorderRef.current = null
      if (recorder && recorder.state !== 'inactive') {
        try {
          recorder.stop()
        } catch {
          // Tracks are stopped below.
        }
      }
      const stream = streamRef.current
      streamRef.current = null
      stream?.getTracks().forEach((track) => track.stop())
      if (rafRef.current) cancelAnimationFrame(rafRef.current)
      if (capTimerRef.current) window.clearTimeout(capTimerRef.current)
      const context = audioContextRef.current
      audioContextRef.current = null
      if (context && context.state !== 'closed') void context.close()
    }
  }, [])

  useEffect(() => {
    if (phase !== 'recording' && phase !== 'uploading' && !retryReady) return
    const warn = (event: BeforeUnloadEvent) => {
      event.preventDefault()
      event.returnValue = ''
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [phase, retryReady])

  useEffect(() => {
    const sync = () => setPageVisible(document.visibilityState === 'visible')
    document.addEventListener('visibilitychange', sync)
    return () => document.removeEventListener('visibilitychange', sync)
  }, [])

  const showBar = phase === 'recording' || phase === 'uploading' || retryReady
  const live = phase === 'recording' && !retryReady

  useEffect(() => {
    const node = barRef.current
    if (!node || !showBar) return
    const observer = new IntersectionObserver(([entry]) => {
      setOnScreen(entry?.isIntersecting ?? true)
    })
    observer.observe(node)
    return () => observer.disconnect()
  }, [showBar])

  const pulse = live && pageVisible && onScreen

  return (
    <div className="flex flex-wrap items-center gap-2">
      {showBar ? (
        <div ref={barRef} className="flex flex-wrap items-center gap-2 bg-sunken px-2 py-1.5" role="group" aria-label="Voice recording">
          <span className={cn('size-2 shrink-0 bg-danger', pulse && 'voice-rec-pulse')} aria-hidden="true" />
          <span className="tabular-nums text-sm">{formatClock(elapsed)}</span>
          <span className="block h-2 w-24 overflow-hidden bg-background" aria-hidden="true">
            <span ref={bindMeter} className="block h-full w-full origin-left bg-foreground" />
          </span>
          <Button type="button" size="sm" variant="ghost" onClick={cancel} disabled={phase === 'uploading'}>
            Cancel
          </Button>
          <Button type="button" size="sm" onClick={send} disabled={phase === 'uploading'}>
            {phase === 'uploading' ? 'Sending…' : 'Send'}
          </Button>
        </div>
      ) : (
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="size-8 px-0"
          aria-label="Record voice note"
          onClick={() => void start()}
          disabled={phase === 'requesting'}
        >
          <Mic size={16} aria-hidden="true" />
        </Button>
      )}
      {phase === 'requesting' ? <p className="text-sm text-muted">Asking for the microphone…</p> : null}
      {notice ? <p className="text-sm text-pretty text-muted">{notice}</p> : null}
      {error ? (
        <p className="text-sm text-pretty text-danger" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  )
}
