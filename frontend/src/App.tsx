import { Activity, CircleCheck, Info } from 'lucide-react'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'

import {
  CancelModelDownload,
  CancelTranscription,
  DownloadModel,
  ExportMarkdown,
  GetInitialInput,
  ListModels,
  OpenAudioFile,
  PickAudioFile,
  Transcribe,
} from '../wailsjs/go/main/App'
import type { domain as WailsDomain } from '../wailsjs/go/models'
import { ImportPanel } from './components/ImportPanel'
import { ModelPanel } from './components/ModelPanel'
import { Toolbar } from './components/Toolbar'
import { TranscriptEditor } from './components/TranscriptEditor'
import { TranscriptionOptionsPanel, type TranscriptionLanguageMode } from './components/TranscriptionOptionsPanel'
import { Progress } from './components/ui/progress'
import { formatFileSize, formatTimestamp } from './lib/format'
import { onWailsEvent } from './lib/events'
import type {
  AudioSource,
  ModelDownloadFailureEvent,
  ModelInfo,
  ProgressEvent,
  TranscriptSession,
  TranscriptSegment,
  TranscriptionCanceledEvent,
  TranscriptionCompleteEvent,
  TranscriptionErrorEvent,
} from './types'

type TranscriptionTerminalEvent =
  | TranscriptionCompleteEvent
  | TranscriptionErrorEvent
  | TranscriptionCanceledEvent

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

function App() {
  const [source, setSource] = useState<AudioSource | null>(null)
  const [models, setModels] = useState<ModelInfo[]>([])
  const [selectedModel, setSelectedModel] = useState<ModelInfo | null>(null)
  const [session, setSession] = useState<TranscriptSession | null>(null)
  const [segments, setSegments] = useState<TranscriptSegment[]>([])
  const [modelProgress, setModelProgress] = useState<ProgressEvent | null>(null)
  const [transcriptionProgress, setTranscriptionProgress] = useState<ProgressEvent | null>(null)
  const [currentJobId, setCurrentJobId] = useState<string | null>(null)
  const [languageMode, setLanguageMode] = useState<TranscriptionLanguageMode>('auto')
  const [customLanguage, setCustomLanguage] = useState('')
  const [busy, setBusy] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [status, setStatus] = useState('Ready')
  const currentJobRef = useRef<string | null>(null)
  const isStartingTranscriptionRef = useRef(false)
  const pendingTerminalEventsRef = useRef<Map<string, TranscriptionTerminalEvent>>(new Map())

  const refreshModels = useCallback(async () => {
    try {
      const next = await ListModels()
      setModels(next)
      setSelectedModel((current) => {
        if (current) {
          const replacement = next.find((model) => model.id === current.id)
          if (replacement?.downloaded) {
            return replacement
          }
        }
        return next.find((model) => model.downloaded) ?? null
      })
    } catch (error) {
      setStatus(`Could not load the model catalog: ${errorMessage(error)}`)
    }
  }, [])

  const clearCurrentTranscription = useCallback(() => {
    setBusy(false)
    setCurrentJobId(null)
    currentJobRef.current = null
    setTranscriptionProgress(null)
  }, [])

  const handleTerminalEvent = useCallback(
    (event: TranscriptionTerminalEvent) => {
      const currentJob = currentJobRef.current
      if (!currentJob || event.jobId !== currentJob) {
        if (isStartingTranscriptionRef.current) {
          pendingTerminalEventsRef.current.set(event.jobId, event)
        }
        return
      }

      pendingTerminalEventsRef.current.delete(event.jobId)
      if ('session' in event) {
        setSession(event.session)
        setSegments(event.session.edited ?? [])
        clearCurrentTranscription()
        setStatus('Transcription complete')
        return
      }
      clearCurrentTranscription()
      if ('error' in event) {
        setStatus(`Transcription failed: ${event.error}`)
        return
      }
      setStatus('Transcription canceled')
    },
    [clearCurrentTranscription],
  )

  useEffect(() => {
    void refreshModels()
    void Promise.resolve()
      .then(() => GetInitialInput())
      .then((initial) => {
        if (initial) {
          setSource(initial)
          setStatus('Audio loaded')
        }
      })
      .catch((error) => setStatus(`Could not open the audio file: ${errorMessage(error)}`))
  }, [refreshModels])

  useEffect(() => {
    const disposers = [
      onWailsEvent<ProgressEvent>('model-download-progress', (event) => {
        setModelProgress(event)
        if (event.progress >= 1) {
          setStatus(event.message ? `${event.message} downloaded` : 'Model downloaded')
          setModelProgress(null)
          void refreshModels()
        } else {
          setStatus(event.message ? `Downloading ${event.message}` : 'Downloading model')
        }
      }),
      onWailsEvent<ModelDownloadFailureEvent>('model-download-canceled', (event) => {
        setModelProgress(null)
        setStatus(`Model download canceled: ${event.modelId}`)
        void refreshModels()
      }),
      onWailsEvent<ModelDownloadFailureEvent>('model-download-error', (event) => {
        setModelProgress(null)
        setStatus(`Model download failed: ${event.error || event.modelId}`)
        void refreshModels()
      }),
      onWailsEvent<ProgressEvent>('transcription-progress', (event) => {
        if (currentJobRef.current && event.jobId === currentJobRef.current) {
          setTranscriptionProgress(event)
          setStatus(event.message || 'Transcribing')
        }
      }),
      onWailsEvent<TranscriptionCompleteEvent>('transcription-complete', (event) => {
        handleTerminalEvent(event)
      }),
      onWailsEvent<TranscriptionErrorEvent>('transcription-error', (event) => {
        handleTerminalEvent(event)
      }),
      onWailsEvent<TranscriptionCanceledEvent>('transcription-canceled', (event) => {
        handleTerminalEvent(event)
      }),
    ]

    return () => {
      disposers.forEach((dispose) => dispose())
    }
  }, [handleTerminalEvent, refreshModels])

  const canTranscribe = useMemo(() => Boolean(source && selectedModel?.downloaded), [source, selectedModel])
  const canExport = useMemo(() => Boolean(session && segments.length > 0), [segments.length, session])
  const selectedLanguage = useMemo(() => {
    if (languageMode !== 'custom') {
      return languageMode
    }

    return customLanguage.trim() || 'auto'
  }, [customLanguage, languageMode])

  async function handlePick() {
    try {
      const picked = await PickAudioFile()
      if (picked) {
        setSource(picked)
        setSession(null)
        setSegments([])
        setStatus('Audio loaded')
      }
    } catch (error) {
      setStatus(`Could not open the audio file: ${errorMessage(error)}`)
    }
  }

  async function handleDropPath(path: string) {
    try {
      const opened = await OpenAudioFile(path)
      if (opened) {
        setSource(opened)
        setSession(null)
        setSegments([])
        setStatus('Audio loaded')
      }
    } catch (error) {
      setStatus(`Could not open the audio file: ${errorMessage(error)}`)
    }
  }

  async function handleDownload(model: ModelInfo) {
    setModelProgress({ jobId: model.id, kind: 'model-download', progress: 0, message: model.name })
    setStatus(`Downloading ${model.name}`)
    try {
      await DownloadModel(model.id)
    } catch (error) {
      setModelProgress(null)
      setStatus(`Model download failed: ${errorMessage(error)}`)
      void refreshModels()
    }
  }

  async function handleCancelDownload(model: ModelInfo) {
    try {
      await CancelModelDownload(model.id)
      setModelProgress(null)
      setStatus(`Canceling download of ${model.name}`)
    } catch (error) {
      setStatus(`Could not cancel the download: ${errorMessage(error)}`)
    }
  }

  async function handleTranscribe() {
    if (!source || !selectedModel?.downloaded) {
      return
    }

    pendingTerminalEventsRef.current.clear()
    isStartingTranscriptionRef.current = true
    setBusy(true)
    setSession(null)
    setSegments([])
    setTranscriptionProgress({ jobId: '', kind: 'transcription', progress: 0, message: 'Starting transcription' })
    setStatus('Starting transcription')
    try {
      const job = await Transcribe(source, selectedModel, { language: selectedLanguage })
      currentJobRef.current = job.id
      setCurrentJobId(job.id)
      isStartingTranscriptionRef.current = false
      const pendingTerminalEvent = pendingTerminalEventsRef.current.get(job.id)
      if (pendingTerminalEvent) {
        pendingTerminalEventsRef.current.clear()
        handleTerminalEvent(pendingTerminalEvent)
        return
      }
      pendingTerminalEventsRef.current.clear()
      setTranscriptionProgress({ jobId: job.id, kind: 'transcription', progress: 0, message: 'Transcribing' })
      setStatus('Transcribing')
    } catch (error) {
      isStartingTranscriptionRef.current = false
      pendingTerminalEventsRef.current.clear()
      currentJobRef.current = null
      setCurrentJobId(null)
      setBusy(false)
      setTranscriptionProgress(null)
      setStatus(`Transcription failed: ${errorMessage(error)}`)
    }
  }

  async function handleCancelTranscription() {
    if (!currentJobRef.current) {
      return
    }
    try {
      await CancelTranscription(currentJobRef.current)
      setStatus('Canceling transcription')
    } catch (error) {
      setStatus(`Could not cancel transcription: ${errorMessage(error)}`)
    }
  }

  async function handleExport() {
    if (!session || segments.length === 0 || busy || exporting) {
      return
    }

    const next = { ...session, edited: segments }
    setExporting(true)
    setStatus('Exporting Markdown')
    try {
      const path = await ExportMarkdown(next as unknown as WailsDomain.TranscriptSession)
      setSession(next)
      setStatus(path ? `Exported: ${path}` : 'Export canceled')
    } catch (error) {
      setStatus(`Export failed: ${errorMessage(error)}`)
    } finally {
      setExporting(false)
    }
  }

  return (
    <main className="min-h-screen bg-zinc-100 text-zinc-950">
      <Toolbar
        canTranscribe={canTranscribe}
        canExport={canExport}
        isBusy={busy || exporting}
        isTranscribing={busy}
        onTranscribe={handleTranscribe}
        onCancelTranscription={handleCancelTranscription}
        onExport={handleExport}
      />
      <div className="mx-auto grid max-w-7xl grid-cols-[minmax(0,1fr)] gap-4 p-4 lg:grid-cols-[360px_minmax(0,1fr)]">
        <aside className="contents lg:grid lg:min-w-0 lg:content-start lg:gap-4">
          <ImportPanel source={source} disabled={busy} onPick={handlePick} onDropPath={handleDropPath} />
          <TranscriptionOptionsPanel
            languageMode={languageMode}
            customLanguage={customLanguage}
            disabled={busy}
            onLanguageModeChange={setLanguageMode}
            onCustomLanguageChange={setCustomLanguage}
          />
          <ModelPanel
            models={models}
            selected={selectedModel}
            progress={modelProgress}
            disabled={busy || Boolean(modelProgress)}
            onSelect={(model) => {
              setSelectedModel(model)
              setStatus(`${model.name} selected`)
            }}
            onDownload={handleDownload}
            onCancelDownload={handleCancelDownload}
          />
        </aside>

        <section className={`grid min-w-0 content-start gap-4 rounded-md border border-zinc-300 bg-white p-4 lg:order-none lg:min-h-[620px] ${busy || session ? 'order-first' : ''}`}>
          <div className="flex min-w-0 max-w-full flex-wrap items-start justify-between gap-4 overflow-hidden border-b border-zinc-200 pb-4">
            <div className="min-w-0">
              <h1 className="wrap-anywhere text-lg font-semibold text-zinc-950">
                {source ? source.name : 'No audio selected'}
              </h1>
              <p className="mt-1 truncate text-sm text-zinc-500">
                {source ? (
                  <>
                    {source.durationMs > 0 && `${formatTimestamp(source.durationMs)} · `}
                    {formatFileSize(source.size)}
                  </>
                ) : 'Choose or drop an audio file to begin.'}
              </p>
            </div>
            <div className="flex min-w-0 w-full max-w-full items-center gap-2 rounded-md border border-zinc-200 bg-zinc-50 px-3 py-2 text-sm text-zinc-600 sm:w-auto sm:min-w-52">
              {busy ? (
                <Activity className="size-4 shrink-0 text-emerald-600" aria-hidden="true" />
              ) : status === 'Transcription complete' ? (
                <CircleCheck className="size-4 shrink-0 text-emerald-600" aria-hidden="true" />
              ) : (
                <Info className="size-4 shrink-0 text-zinc-500" aria-hidden="true" />
              )}
              <span role="status" className="min-w-0 wrap-anywhere">{status}</span>
            </div>
          </div>

          {transcriptionProgress && (
            <Progress value={transcriptionProgress.progress} label={transcriptionProgress.message || 'Transcription'} />
          )}

          <TranscriptEditor segments={segments} completed={session !== null} onChange={setSegments} />

          {session && (
            <p className="wrap-anywhere text-xs text-zinc-500">
              Session {session.id} · {session.modelName} · {currentJobId ? `Job ${currentJobId}` : 'Complete'}
            </p>
          )}
        </section>
      </div>
    </main>
  )
}

export default App
