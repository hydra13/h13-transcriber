import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ImportPanel } from './ImportPanel'
import type { AudioSource } from '../types'

describe('ImportPanel', () => {
  it('shows the chosen audio source and calls the picker action', () => {
    const source: AudioSource = {
      path: '/audio/interview.wav',
      name: 'interview.wav',
      size: 1024,
      durationMs: 30_000,
    }
    const onPick = vi.fn()

    render(<ImportPanel source={source} onPick={onPick} onDropPath={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: /choose file/i }))

    expect(screen.getByText('interview.wav')).toBeInTheDocument()
    expect(screen.getByText('/audio/interview.wav')).toBeInTheDocument()
    expect(onPick).toHaveBeenCalledOnce()
  })

  it('disables pick and drop actions when requested', () => {
    const onPick = vi.fn()
    const onDropPath = vi.fn()
    const file = new File(['audio'], 'call.mp3', { type: 'audio/mpeg' })
    Object.defineProperty(file, 'path', { value: '/tmp/call.mp3' })

    render(<ImportPanel source={null} disabled onPick={onPick} onDropPath={onDropPath} />)
    fireEvent.click(screen.getByRole('button', { name: /choose file/i }))
    fireEvent.drop(screen.getByLabelText('Audio import'), {
      dataTransfer: {
        files: {
          item: (index: number) => (index === 0 ? file : null),
        },
      },
    })

    expect(screen.getByRole('button', { name: /choose file/i })).toBeDisabled()
    expect(onPick).not.toHaveBeenCalled()
    expect(onDropPath).not.toHaveBeenCalled()
  })


  it('reads a runtime file path from dropped files', () => {
    const onDropPath = vi.fn()
    const file = new File(['audio'], 'call.mp3', { type: 'audio/mpeg' })
    Object.defineProperty(file, 'path', { value: '/tmp/call.mp3' })

    render(<ImportPanel source={null} onPick={vi.fn()} onDropPath={onDropPath} />)
    fireEvent.drop(screen.getByLabelText('Audio import'), {
      dataTransfer: {
        files: {
          item: (index: number) => (index === 0 ? file : null),
        },
      },
    })

    expect(onDropPath).toHaveBeenCalledWith('/tmp/call.mp3')
  })
})
