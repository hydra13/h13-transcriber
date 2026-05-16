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

  it('defaults to a non-submit button type and allows overrides', () => {
    render(
      <>
        <Button>Default action</Button>
        <Button type="submit">Submit action</Button>
      </>,
    )

    expect(screen.getByRole('button', { name: 'Default action' })).toHaveAttribute('type', 'button')
    expect(screen.getByRole('button', { name: 'Submit action' })).toHaveAttribute('type', 'submit')
  })
})
