import { FileText, Play, X } from 'lucide-react'

import { Button } from './ui/button'

type Props = {
  canTranscribe: boolean
  canExport: boolean
  isBusy: boolean
  isTranscribing: boolean
  onTranscribe: () => void
  onCancelTranscription: () => void
  onExport: () => void
}

export function Toolbar({
  canTranscribe,
  canExport,
  isBusy,
  isTranscribing,
  onTranscribe,
  onCancelTranscription,
  onExport,
}: Props) {
  return (
    <header className="flex min-h-14 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-zinc-200 bg-white px-4 py-2">
      <div className="min-w-0 text-sm font-semibold text-zinc-950">H13Transcriber</div>
      <div className="flex max-w-full flex-wrap gap-2">
        <Button type="button" disabled={!canTranscribe || isBusy} onClick={onTranscribe}>
          <Play className="size-4" aria-hidden="true" />
          {isTranscribing ? 'Transcribing' : 'Transcribe'}
        </Button>
        {isTranscribing && (
          <Button type="button" aria-label="Cancel transcription" onClick={onCancelTranscription}>
            <X className="size-4" aria-hidden="true" />
            Cancel
          </Button>
        )}
        <Button type="button" disabled={!canExport || isBusy} onClick={onExport}>
          <FileText className="size-4" aria-hidden="true" />
          Export Markdown
        </Button>
      </div>
    </header>
  )
}
