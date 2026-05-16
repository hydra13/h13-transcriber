import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { Progress } from './progress'

describe('Progress', () => {
  it('renders the formatted percentage for the current value', () => {
    render(<Progress label="Model download" value={0.625} />)

    expect(screen.getByText('Model download')).toBeInTheDocument()
    expect(screen.getByText('63%')).toBeInTheDocument()
  })

  it('exposes progress semantics for assistive technology', () => {
    render(<Progress label="Transcription" value={1.5} />)

    const progress = screen.getByRole('progressbar', { name: 'Transcription' })
    expect(progress).toHaveAttribute('aria-valuemin', '0')
    expect(progress).toHaveAttribute('aria-valuemax', '100')
    expect(progress).toHaveAttribute('aria-valuenow', '100')
    expect(progress).toHaveAttribute('aria-valuetext', '100%')
  })
})
