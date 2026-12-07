import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { TranscriptionOptionsPanel } from './TranscriptionOptionsPanel'

describe('TranscriptionOptionsPanel', () => {
  it('offers auto, preset, and custom language modes', () => {
    const onLanguageModeChange = vi.fn()

    render(
      <TranscriptionOptionsPanel
        languageMode="auto"
        customLanguage=""
        onLanguageModeChange={onLanguageModeChange}
        onCustomLanguageChange={vi.fn()}
      />,
    )

    const select = screen.getByLabelText('Transcription language')

    expect(select).toHaveValue('auto')
    expect(screen.getByRole('option', { name: 'Detect automatically' })).toHaveValue('auto')
    expect(screen.getByRole('option', { name: 'Russian' })).toHaveValue('ru')
    expect(screen.getByRole('option', { name: 'English' })).toHaveValue('en')
    expect(screen.getByRole('option', { name: 'Custom code' })).toHaveValue('custom')

    fireEvent.change(select, { target: { value: 'ru' } })
    fireEvent.change(select, { target: { value: 'en' } })
    fireEvent.change(select, { target: { value: 'custom' } })

    expect(onLanguageModeChange).toHaveBeenNthCalledWith(1, 'ru')
    expect(onLanguageModeChange).toHaveBeenNthCalledWith(2, 'en')
    expect(onLanguageModeChange).toHaveBeenNthCalledWith(3, 'custom')
  })

  it('shows a custom language input only in custom mode', () => {
    const onCustomLanguageChange = vi.fn()
    const { rerender } = render(
      <TranscriptionOptionsPanel
        languageMode="auto"
        customLanguage=""
        onLanguageModeChange={vi.fn()}
        onCustomLanguageChange={onCustomLanguageChange}
      />,
    )

    expect(screen.queryByLabelText('Custom language code')).not.toBeInTheDocument()

    rerender(
      <TranscriptionOptionsPanel
        languageMode="custom"
        customLanguage="de"
        onLanguageModeChange={vi.fn()}
        onCustomLanguageChange={onCustomLanguageChange}
      />,
    )

    const input = screen.getByLabelText('Custom language code')

    expect(input).toHaveValue('de')

    fireEvent.change(input, { target: { value: 'uk' } })

    expect(onCustomLanguageChange).toHaveBeenCalledWith('uk')
  })

  it('blocks language controls when disabled', () => {
    const onLanguageModeChange = vi.fn()
    const onCustomLanguageChange = vi.fn()

    render(
      <TranscriptionOptionsPanel
        languageMode="custom"
        customLanguage="fr"
        disabled
        onLanguageModeChange={onLanguageModeChange}
        onCustomLanguageChange={onCustomLanguageChange}
      />,
    )

    const select = screen.getByLabelText('Transcription language')
    const input = screen.getByLabelText('Custom language code')

    fireEvent.change(select, { target: { value: 'en' } })
    fireEvent.change(input, { target: { value: 'pt' } })

    expect(select).toBeDisabled()
    expect(input).toBeDisabled()
    expect(onLanguageModeChange).not.toHaveBeenCalled()
    expect(onCustomLanguageChange).not.toHaveBeenCalled()
  })
})
