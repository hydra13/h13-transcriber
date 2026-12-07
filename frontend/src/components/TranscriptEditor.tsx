import type { TranscriptSegment } from '../types'

type Props = {
  segments: TranscriptSegment[]
  completed?: boolean
  onChange: (segments: TranscriptSegment[]) => void
}

function toTranscriptText(segments: TranscriptSegment[]) {
  return segments.map((segment) => segment.text).join('\n')
}

function toEditedTranscriptSegment(segments: TranscriptSegment[], text: string): TranscriptSegment {
  const first = segments[0]
  const last = segments[segments.length - 1]

  return {
    ...first,
    endMs: last.endMs,
    text,
  }
}

export function TranscriptEditor({ segments, completed = false, onChange }: Props) {
  if (segments.length === 0) {
    return (
      <section className="min-w-0 max-w-full rounded-md border border-zinc-200 bg-white p-6 text-sm text-zinc-500">
        {completed ? 'No speech detected.' : 'Your transcript will appear here.'}
      </section>
    )
  }

  return (
    <section
      aria-label="Transcript editor"
      className="grid min-w-0 max-w-full gap-2"
    >
      <label htmlFor="transcript-text" className="text-sm font-medium text-zinc-900">Transcript</label>
      <textarea
        id="transcript-text"
        className="min-h-56 w-full resize-y rounded-md border border-zinc-200 p-3 text-sm leading-6 text-zinc-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 lg:min-h-[396px]"
        value={toTranscriptText(segments)}
        onChange={(event) => {
          onChange([toEditedTranscriptSegment(segments, event.target.value)])
        }}
      />
    </section>
  )
}
