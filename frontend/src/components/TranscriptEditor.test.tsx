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

describe('TranscriptEditor', () => {
  it('shows an empty transcript placeholder', () => {
    render(<TranscriptEditor segments={[]} onChange={vi.fn()} />)

    expect(screen.getByText(/transcript will appear/i)).toBeInTheDocument()
  })

  it('emits a copied segment list when segment text changes', () => {
    const onChange = vi.fn()
    render(<TranscriptEditor segments={[segment]} onChange={onChange} />)

    fireEvent.change(screen.getByRole('textbox', { name: /segment 00:00:01/i }), {
      target: { value: 'Edited sentence.' },
    })

    expect(screen.getByText('00:00:01 - 00:00:02')).toBeInTheDocument()
    expect(onChange).toHaveBeenCalledWith([{ ...segment, text: 'Edited sentence.' }])
  })
})
