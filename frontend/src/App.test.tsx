import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import type { AudioSource, ModelInfo, TranscriptSession } from './types'

const mocks = vi.hoisted(() => {
  const eventHandlers = new Map<string, (payload: unknown) => void>()
  return {
    eventHandlers,
    CancelModelDownload: vi.fn(),
    CancelTranscription: vi.fn(),
    DownloadModel: vi.fn(),
    ExportMarkdown: vi.fn(),
    EventsOn: vi.fn((name: string, handler: (payload: unknown) => void) => {
      eventHandlers.set(name, handler)
      return vi.fn()
    }),
    GetInitialInput: vi.fn(),
    ListModels: vi.fn(),
    OpenAudioFile: vi.fn(),
    PickAudioFile: vi.fn(),
    Transcribe: vi.fn(),
  }
})

vi.mock('../wailsjs/go/main/App', () => ({
  CancelModelDownload: mocks.CancelModelDownload,
  CancelTranscription: mocks.CancelTranscription,
  DownloadModel: mocks.DownloadModel,
  ExportMarkdown: mocks.ExportMarkdown,
  GetInitialInput: mocks.GetInitialInput,
  ListModels: mocks.ListModels,
  OpenAudioFile: mocks.OpenAudioFile,
  PickAudioFile: mocks.PickAudioFile,
  Transcribe: mocks.Transcribe,
}))

vi.mock('../wailsjs/runtime/runtime', () => ({
  EventsOn: mocks.EventsOn,
}))

const source: AudioSource = {
  path: '/audio/interview.wav',
  name: 'interview.wav',
  size: 1024,
  durationMs: 60_000,
}

const downloadedModel: ModelInfo = {
  id: 'tiny',
  name: 'Tiny',
  fileName: 'ggml-tiny.bin',
  url: 'https://example.test/tiny',
  sizeBytes: 1024,
  description: 'Fast local model',
  downloaded: true,
  path: '/models/tiny.bin',
}

const autoTranscribeOptions = { language: 'auto' }

const missingModel: ModelInfo = {
  ...downloadedModel,
  id: 'base',
  name: 'Base',
  downloaded: false,
  path: '',
}

const completedSession = {
  id: 'session-1',
  sourcePath: source.path,
  sourceName: source.name,
  createdAt: '2026-05-16T00:00:00Z',
  updatedAt: '2026-05-16T00:00:00Z',
  modelId: downloadedModel.id,
  modelName: downloadedModel.name,
  engineId: 'whisper.cpp',
  original: [],
  edited: [
    {
      id: 'segment-1',
      startMs: 0,
      endMs: 1200,
      text: 'Completed transcript.',
    },
  ],
} satisfies TranscriptSession

async function renderApp() {
  const { default: App } = await import('./App')
  return render(<App />)
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((promiseResolve, promiseReject) => {
    resolve = promiseResolve
    reject = promiseReject
  })
  return { promise, resolve, reject }
}

describe('App workflow', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.eventHandlers.clear()
    mocks.CancelModelDownload.mockResolvedValue(undefined)
    mocks.CancelTranscription.mockResolvedValue(undefined)
    mocks.DownloadModel.mockResolvedValue(undefined)
    mocks.ExportMarkdown.mockResolvedValue('/exports/interview.md')
    mocks.GetInitialInput.mockResolvedValue(source)
    mocks.ListModels.mockResolvedValue([downloadedModel, missingModel])
    mocks.OpenAudioFile.mockResolvedValue(source)
    mocks.PickAudioFile.mockResolvedValue(source)
    mocks.Transcribe.mockResolvedValue({ id: 'job-1' })
  })

  it('renders a status message if the Wails startup API is unavailable', async () => {
    mocks.GetInitialInput.mockImplementation(() => {
      throw new Error('wails unavailable')
    })

    await renderApp()

    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('Could not open the audio file: wails unavailable'))
  })

  it.each([
    [0, 2_500_000, '2.5 MB'],
    [60_000, 1_500, '00:01:00 · 1.5 kB'],
    [0, 1, '1 byte'],
    [0, 0, '0 bytes'],
  ])('shows file metadata for duration %i and size %i', async (durationMs, size, expected) => {
    mocks.GetInitialInput.mockResolvedValue({ ...source, durationMs, size })
    await renderApp()

    expect(await screen.findByText(expected)).toBeInTheDocument()
  })

  it('selects a downloaded model by default and completes transcription from Wails events', async () => {
    await renderApp()

    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)

    await waitFor(() => expect(mocks.Transcribe).toHaveBeenCalledWith(source, downloadedModel, autoTranscribeOptions))
    mocks.eventHandlers.get('transcription-complete')?.({
      jobId: 'job-1',
      session: completedSession,
    })

    expect(await screen.findByDisplayValue('Completed transcript.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /transcribe/i })).toBeEnabled()
  })

  it('passes the selected language option to transcription', async () => {
    await renderApp()

    fireEvent.change(await screen.findByLabelText(/language/i), { target: { value: 'ru' } })
    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)

    await waitFor(() => expect(mocks.Transcribe).toHaveBeenCalledWith(source, downloadedModel, { language: 'ru' }))
  })

  it('shows an empty result when the engine returns no transcript segments', async () => {
    await renderApp()
    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)
    mocks.eventHandlers.get('transcription-complete')?.({
      jobId: 'job-1',
      session: { ...completedSession, original: null, edited: null },
    })

    expect(await screen.findByText('No speech detected.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /export/i })).toBeDisabled()
  })

  it('passes a custom language code to transcription', async () => {
    await renderApp()

    fireEvent.change(await screen.findByLabelText(/language/i), { target: { value: 'custom' } })
    fireEvent.change(screen.getByRole('textbox', { name: /custom language/i }), { target: { value: 'de' } })
    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)

    await waitFor(() => expect(mocks.Transcribe).toHaveBeenCalledWith(source, downloadedModel, { language: 'de' }))
  })

  it('exports the edited transcript through the backend and reports the target path', async () => {
    await renderApp()

    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)
    await waitFor(() => expect(mocks.Transcribe).toHaveBeenCalledWith(source, downloadedModel, autoTranscribeOptions))
    mocks.eventHandlers.get('transcription-complete')?.({
      jobId: 'job-1',
      session: completedSession,
    })

    const segment = await screen.findByDisplayValue('Completed transcript.')
    fireEvent.change(segment, { target: { value: 'Edited in the UI.' } })
    const exportButton = screen.getByRole('button', { name: /export/i })
    await waitFor(() => expect(exportButton).toBeEnabled())
    fireEvent.click(exportButton)

    await waitFor(() =>
      expect(mocks.ExportMarkdown).toHaveBeenCalledWith({
        ...completedSession,
        edited: [{ ...completedSession.edited[0], text: 'Edited in the UI.' }],
      }),
    )
    expect(await screen.findByText(/exported: \/exports\/interview\.md/i)).toBeInTheDocument()
  })

  it('reports canceled markdown export without changing the edited session', async () => {
    mocks.ExportMarkdown.mockResolvedValue('')
    await renderApp()

    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)
    await waitFor(() => expect(mocks.Transcribe).toHaveBeenCalledWith(source, downloadedModel, autoTranscribeOptions))
    mocks.eventHandlers.get('transcription-complete')?.({
      jobId: 'job-1',
      session: completedSession,
    })

    const segment = await screen.findByDisplayValue('Completed transcript.')
    fireEvent.change(segment, { target: { value: 'Unsaved canceled edit.' } })
    fireEvent.click(await screen.findByRole('button', { name: /export/i }))

    expect(await screen.findByText(/export canceled/i)).toBeInTheDocument()
    expect(screen.getByDisplayValue('Unsaved canceled edit.')).toBeInTheDocument()
  })

  it('keeps completion that arrives before Transcribe returns the job id', async () => {
    const transcription = deferred<{ id: string }>()
    mocks.Transcribe.mockReturnValue(transcription.promise)
    await renderApp()

    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)
    await waitFor(() => expect(mocks.Transcribe).toHaveBeenCalledWith(source, downloadedModel, autoTranscribeOptions))

    mocks.eventHandlers.get('transcription-complete')?.({
      jobId: 'job-1',
      session: completedSession,
    })
    transcription.resolve({ id: 'job-1' })

    expect(await screen.findByDisplayValue('Completed transcript.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /transcribe/i })).toBeEnabled()
  })

  it('does not allow source changes while transcription is running', async () => {
    const transcription = deferred<{ id: string }>()
    mocks.Transcribe.mockReturnValue(transcription.promise)
    await renderApp()

    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)

    expect(await screen.findByRole('button', { name: /choose file/i })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: /choose file/i }))

    expect(mocks.PickAudioFile).not.toHaveBeenCalled()
  })

  it('cancels the current transcription job from the toolbar', async () => {
    const transcription = deferred<{ id: string }>()
    mocks.Transcribe.mockReturnValue(transcription.promise)
    await renderApp()

    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())
    fireEvent.click(transcribe)
    transcription.resolve({ id: 'job-1' })

    const cancel = await screen.findByRole('button', { name: /cancel transcription/i })
    fireEvent.click(cancel)

    expect(mocks.CancelTranscription).toHaveBeenCalledWith('job-1')
  })

  it('ignores terminal events that arrive outside the pending job-start window', async () => {
    await renderApp()
    const transcribe = await screen.findByRole('button', { name: /transcribe/i })
    await waitFor(() => expect(transcribe).toBeEnabled())

    mocks.eventHandlers.get('transcription-complete')?.({
      jobId: 'stale-job',
      session: completedSession,
    })

    expect(screen.queryByDisplayValue('Completed transcript.')).not.toBeInTheDocument()
    expect(transcribe).toBeEnabled()
  })

  it('refreshes model status after a download reaches completion', async () => {
    mocks.ListModels
      .mockResolvedValueOnce([missingModel])
      .mockResolvedValueOnce([{ ...missingModel, downloaded: true, path: '/models/base.bin' }])
    mocks.GetInitialInput.mockResolvedValue(null)

    await renderApp()
    fireEvent.click(await screen.findByRole('button', { name: /download base/i }))
    mocks.eventHandlers.get('model-download-progress')?.({
      jobId: 'base',
      kind: 'model-download',
      progress: 1,
      message: 'Base',
    })

    await waitFor(() => expect(mocks.ListModels).toHaveBeenCalledTimes(2))
    expect(await screen.findByRole('button', { name: /selected base/i })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Base downloaded')
  })

  it('serializes model downloads in the UI while one download is active', async () => {
    const anotherMissingModel = {
      ...missingModel,
      id: 'small',
      name: 'Small',
    }
    mocks.ListModels.mockResolvedValue([missingModel, anotherMissingModel])
    mocks.GetInitialInput.mockResolvedValue(null)

    await renderApp()
    fireEvent.click(await screen.findByRole('button', { name: /download base/i }))

    expect(screen.getByRole('button', { name: /cancel download of base/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^download base$/i })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: /download small/i })).toBeDisabled()
  })

  it('cancels the active model download', async () => {
    mocks.ListModels.mockResolvedValue([missingModel])
    mocks.GetInitialInput.mockResolvedValue(null)

    await renderApp()
    fireEvent.click(await screen.findByRole('button', { name: /download base/i }))
    fireEvent.click(await screen.findByRole('button', { name: /cancel download/i }))

    expect(mocks.CancelModelDownload).toHaveBeenCalledWith('base')
  })
})
