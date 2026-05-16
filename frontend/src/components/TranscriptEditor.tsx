import type { TranscriptSegment } from '../types'
import { formatTimestamp } from '../lib/format'

type Props = {
  segments: TranscriptSegment[]
  onChange: (segments: TranscriptSegment[]) => void
}

export function TranscriptEditor({ segments, onChange }: Props) {
  if (segments.length === 0) {
    return (
      <section className="min-w-0 max-w-full rounded-md border border-zinc-200 bg-white p-6 text-sm text-zinc-500">
        Transcript will appear here.
      </section>
    )
  }

  return (
    <section
      aria-label="Transcript editor"
      className="grid min-w-0 max-w-full max-h-[620px] gap-2 overflow-auto rounded-md border border-zinc-200 bg-white p-3"
    >
      {segments.map((segment, index) => {
        const timestamp = `${formatTimestamp(segment.startMs)} - ${formatTimestamp(segment.endMs)}`

        return (
          <div
            key={segment.id}
            className="grid gap-2 rounded border border-zinc-100 p-2 sm:grid-cols-[150px_minmax(0,1fr)] sm:gap-3"
          >
            <div className="text-xs tabular-nums text-zinc-500">{timestamp}</div>
            <textarea
              aria-label={`Segment ${formatTimestamp(segment.startMs)}`}
              className="min-h-16 resize-y rounded border border-zinc-200 p-2 text-sm leading-6 text-zinc-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500"
              value={segment.text}
              onChange={(event) => {
                const next = [...segments]
                next[index] = { ...segment, text: event.target.value }
                onChange(next)
              }}
            />
          </div>
        )
      })}
    </section>
  )
}
