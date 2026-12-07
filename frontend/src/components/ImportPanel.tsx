import { Upload } from 'lucide-react'

import type { AudioSource } from '../types'
import { Button } from './ui/button'

type FileWithPath = File & {
  path?: string
}

type Props = {
  source: AudioSource | null
  disabled?: boolean
  onPick: () => void
  onDropPath: (path: string) => void
}

function getDroppedPath(file: File | null): string | null {
  const candidate = file as FileWithPath | null
  return candidate?.path || null
}

export function ImportPanel({ source, disabled = false, onPick, onDropPath }: Props) {
  return (
    <section
      aria-label="Audio import"
      className="flex min-h-40 flex-col items-center justify-center gap-3 rounded-md border border-dashed border-zinc-300 bg-white p-6 text-center"
      onDragOver={(event) => event.preventDefault()}
      onDrop={(event) => {
        event.preventDefault()
        if (disabled) {
          return
        }
        const path = getDroppedPath(event.dataTransfer.files.item(0))
        if (path) {
          onDropPath(path)
        }
      }}
    >
      <Upload className="size-8 text-zinc-500" aria-hidden="true" />
      <div className="grid max-w-full gap-1">
        <div className="truncate text-sm font-medium text-zinc-900">
          {source ? source.name : 'Drop an MP3 or WAV file here'}
        </div>
        {source && <div className="truncate text-xs text-zinc-500">{source.path}</div>}
      </div>
      <Button type="button" disabled={disabled} onClick={onPick}>
        Choose file
      </Button>
    </section>
  )
}
