import { Check, Download, X } from 'lucide-react'

import type { ModelInfo, ProgressEvent } from '../types'
import { Button } from './ui/button'
import { Progress } from './ui/progress'

type Props = {
  models: ModelInfo[]
  selected: ModelInfo | null
  progress: ProgressEvent | null
  disabled?: boolean
  onSelect: (model: ModelInfo) => void
  onDownload: (model: ModelInfo) => void
  onCancelDownload: (model: ModelInfo) => void
}

export function ModelPanel({
  models,
  selected,
  progress,
  disabled = false,
  onSelect,
  onDownload,
  onCancelDownload,
}: Props) {
  if (models.length === 0) {
    return (
      <section className="rounded-md border border-zinc-200 bg-white p-4 text-sm text-zinc-500">
        Model catalog loading.
      </section>
    )
  }

  return (
    <section aria-label="Models" className="grid gap-2">
      {models.map((model) => {
        const isSelected = selected?.id === model.id
        const activeProgress = progress?.jobId === model.id && progress.progress < 1 ? progress : null

        return (
          <article key={model.id} className="rounded-md border border-zinc-200 bg-white p-3">
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <div className="truncate text-sm font-medium text-zinc-900">{model.name}</div>
                <div className="mt-1 line-clamp-2 text-xs leading-5 text-zinc-500">{model.description}</div>
              </div>
              {model.downloaded ? (
                <Button
                  aria-label={isSelected ? `Selected ${model.name}` : `Select ${model.name}`}
                  className={isSelected ? 'border-emerald-500 text-emerald-700' : ''}
                  disabled={disabled}
                  onClick={() => onSelect(model)}
                >
                  {isSelected && <Check className="size-4" aria-hidden="true" />}
                  {isSelected ? 'Selected' : 'Select'}
                </Button>
              ) : (
                <div className="flex shrink-0 gap-2">
                  <Button
                    aria-label={`Download ${model.name}`}
                    disabled={disabled || Boolean(activeProgress)}
                    onClick={() => onDownload(model)}
                  >
                    <Download className="size-4" aria-hidden="true" />
                    Download
                  </Button>
                  {activeProgress && (
                    <Button aria-label={`Cancel download ${model.name}`} onClick={() => onCancelDownload(model)}>
                      <X className="size-4" aria-hidden="true" />
                      Cancel
                    </Button>
                  )}
                </div>
              )}
            </div>
            {activeProgress && (
              <div className="mt-3">
                <Progress value={activeProgress.progress} label={`Downloading ${model.name}`} />
              </div>
            )}
          </article>
        )
      })}
    </section>
  )
}
