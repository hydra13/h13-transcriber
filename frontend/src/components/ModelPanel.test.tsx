import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ModelPanel } from './ModelPanel'
import type { ModelInfo, ProgressEvent } from '../types'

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

const missingModel: ModelInfo = {
  ...downloadedModel,
  id: 'base',
  name: 'Base',
  downloaded: false,
  path: '',
}

describe('ModelPanel', () => {
  it('selects downloaded models and starts downloads for missing models', () => {
    const onSelect = vi.fn()
    const onDownload = vi.fn()

    render(
      <ModelPanel
        models={[downloadedModel, missingModel]}
        selected={downloadedModel}
        progress={null}
        onSelect={onSelect}
        onDownload={onDownload}
        onCancelDownload={vi.fn()}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: /selected/i }))
    fireEvent.click(screen.getByRole('button', { name: /download base/i }))

    expect(onSelect).toHaveBeenCalledWith(downloadedModel)
    expect(onDownload).toHaveBeenCalledWith(missingModel)
  })

  it('shows active download progress for the matching model only', () => {
    const progress: ProgressEvent = {
      jobId: 'base',
      kind: 'model-download',
      progress: 0.42,
      message: 'Downloading base',
    }

    render(
      <ModelPanel
        models={[downloadedModel, missingModel]}
        selected={null}
        progress={progress}
        onSelect={vi.fn()}
        onDownload={vi.fn()}
        onCancelDownload={vi.fn()}
      />,
    )

    expect(screen.getByRole('progressbar', { name: /downloading base/i })).toHaveAttribute('aria-valuenow', '42')
  })

  it('replaces the download action with cancel while a model is downloading', () => {
    const progress: ProgressEvent = {
      jobId: 'base',
      kind: 'model-download',
      progress: 0.42,
      message: 'Downloading base',
    }

    render(
      <ModelPanel
        models={[missingModel]}
        selected={null}
        progress={progress}
        onSelect={vi.fn()}
        onDownload={vi.fn()}
        onCancelDownload={vi.fn()}
      />,
    )

    expect(screen.getByRole('button', { name: /cancel download of base/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^download base$/i })).not.toBeInTheDocument()
  })

  it('disables model actions when locked', () => {
    const onSelect = vi.fn()
    const onDownload = vi.fn()

    render(
      <ModelPanel
        models={[downloadedModel, missingModel]}
        selected={downloadedModel}
        progress={null}
        disabled
        onSelect={onSelect}
        onDownload={onDownload}
        onCancelDownload={vi.fn()}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: /selected tiny/i }))
    fireEvent.click(screen.getByRole('button', { name: /download base/i }))

    expect(screen.getByRole('button', { name: /selected tiny/i })).toBeDisabled()
    expect(screen.getByRole('button', { name: /download base/i })).toBeDisabled()
    expect(onSelect).not.toHaveBeenCalled()
    expect(onDownload).not.toHaveBeenCalled()
  })
})
