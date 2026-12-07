export type TranscriptionLanguageMode = 'auto' | 'ru' | 'en' | 'custom'

type Props = {
  languageMode: TranscriptionLanguageMode
  customLanguage: string
  disabled?: boolean
  onLanguageModeChange: (languageMode: TranscriptionLanguageMode) => void
  onCustomLanguageChange: (customLanguage: string) => void
}

const languageOptions: Array<{ value: TranscriptionLanguageMode; label: string }> = [
  { value: 'auto', label: 'Detect automatically' },
  { value: 'ru', label: 'Russian' },
  { value: 'en', label: 'English' },
  { value: 'custom', label: 'Custom code' },
]

export function TranscriptionOptionsPanel({
  languageMode,
  customLanguage,
  disabled = false,
  onLanguageModeChange,
  onCustomLanguageChange,
}: Props) {
  return (
    <section aria-label="Transcription options" className="grid gap-3 rounded-md border border-zinc-200 bg-white p-4">
      <div className="grid gap-1.5">
        <label htmlFor="transcription-language" className="text-sm font-medium text-zinc-900">
          Transcription language
        </label>
        <select
          id="transcription-language"
          className="min-h-10 rounded-md border border-zinc-300 bg-white px-3 text-sm text-zinc-900 disabled:cursor-not-allowed disabled:bg-zinc-100 disabled:text-zinc-500"
          disabled={disabled}
          value={languageMode}
          onChange={(event) => {
            if (disabled) {
              return
            }
            onLanguageModeChange(event.currentTarget.value as TranscriptionLanguageMode)
          }}
        >
          {languageOptions.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>

      {languageMode === 'custom' && (
        <div className="grid gap-1.5">
          <label htmlFor="custom-language-code" className="text-sm font-medium text-zinc-900">
            Custom language code
          </label>
          <input
            id="custom-language-code"
            className="min-h-10 rounded-md border border-zinc-300 bg-white px-3 text-sm text-zinc-900 disabled:cursor-not-allowed disabled:bg-zinc-100 disabled:text-zinc-500"
            disabled={disabled}
            value={customLanguage}
            onChange={(event) => {
              if (disabled) {
                return
              }
              onCustomLanguageChange(event.currentTarget.value)
            }}
          />
        </div>
      )}
    </section>
  )
}
