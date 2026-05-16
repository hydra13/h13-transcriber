import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { Button } from './button'

describe('Button', () => {
  it('renders disabled state and merges caller classes', () => {
    render(
      <Button disabled className="min-w-24">
        Import
      </Button>,
    )

    const button = screen.getByRole('button', { name: 'Import' })
    expect(button).toBeDisabled()
    expect(button).toHaveClass('inline-flex')
    expect(button).toHaveClass('min-w-24')
  })
})
