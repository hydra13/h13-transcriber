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
      <section className="order-last rounded-md border border-zinc-200 bg-white p-4 text-sm text-zinc-500">
        Loading models…
      </section>
    )
  }

  return (
    <section aria-label="Models" className="order-last grid min-w-0 gap-2">
      {models.map((model) => {
        const isSelected = selected?.id === model.id
        const activeProgress = progress?.jobId === model.id && progress.progress < 1 ? progress : null

        return (
          <article key={model.id} className="overflow-hidden rounded-md border border-zinc-200 bg-white p-3">
            <div className="grid items-start gap-3 sm:grid-cols-[minmax(0,1fr)_auto]">
              <div className="min-w-0">
                <div className="text-sm font-medium text-zinc-900">{model.name}</div>
                <div className="mt-1 text-xs leading-5 text-zinc-500">{model.description}</div>
              </div>
              {model.downloaded ? (
                <Button
                  aria-label={isSelected ? `Selected ${model.name}` : `Select ${model.name}`}
                  className={isSelected ? 'justify-self-start border-emerald-500 text-emerald-700' : 'justify-self-start'}
                  disabled={disabled}
                  onClick={() => onSelect(model)}
                >
                  {isSelected && <Check className="size-4" aria-hidden="true" />}
                  {isSelected ? 'Selected' : 'Select'}
                </Button>
              ) : (
                <div className="flex min-w-0 max-w-full flex-wrap gap-2 xl:justify-end">
                  {activeProgress ? (
                    <Button aria-label={`Cancel download of ${model.name}`} onClick={() => onCancelDownload(model)}>
                      <X className="size-4" aria-hidden="true" />
                      Cancel
                    </Button>
                  ) : (
                    <Button aria-label={`Download ${model.name}`} disabled={disabled} onClick={() => onDownload(model)}>
                      <Download className="size-4" aria-hidden="true" />
                      Download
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
