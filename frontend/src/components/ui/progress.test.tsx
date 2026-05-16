import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { Progress } from './progress'

describe('Progress', () => {
  it('renders the formatted percentage for the current value', () => {
    render(<Progress label="Model download" value={0.625} />)

    expect(screen.getByText('Model download')).toBeInTheDocument()
    expect(screen.getByText('63%')).toBeInTheDocument()
  })
})
