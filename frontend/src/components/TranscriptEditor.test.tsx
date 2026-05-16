import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { TranscriptEditor } from './TranscriptEditor'
import type { TranscriptSegment } from '../types'

const segment: TranscriptSegment = {
  id: 'segment-1',
  startMs: 1000,
  endMs: 2500,
  text: 'Original sentence.',
}

const secondSegment: TranscriptSegment = {
  id: 'segment-2',
  startMs: 3000,
  endMs: 4500,
  text: 'Second sentence.',
}

describe('TranscriptEditor', () => {
  it('shows an empty transcript placeholder', () => {
    render(<TranscriptEditor segments={[]} onChange={vi.fn()} />)

    expect(screen.getByText(/transcript will appear/i)).toBeInTheDocument()
  })

  it('renders the transcript as one editable text field', () => {
    render(<TranscriptEditor segments={[segment, secondSegment]} onChange={vi.fn()} />)

    expect(screen.getByRole('textbox', { name: /^transcript$/i })).toHaveValue(
      'Original sentence.\nSecond sentence.',
    )
    expect(screen.queryByRole('textbox', { name: /segment/i })).not.toBeInTheDocument()
    expect(screen.queryByText('00:00:01 - 00:00:02')).not.toBeInTheDocument()
  })

  it('emits a single edited transcript segment when text changes', () => {
    const onChange = vi.fn()
    render(<TranscriptEditor segments={[segment, secondSegment]} onChange={onChange} />)

    fireEvent.change(screen.getByRole('textbox', { name: /^transcript$/i }), {
      target: { value: 'Edited transcript.' },
    })

    expect(onChange).toHaveBeenCalledWith([
      {
        ...segment,
        endMs: secondSegment.endMs,
        text: 'Edited transcript.',
      },
    ])
  })
})
