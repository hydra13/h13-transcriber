export type AudioSource = {
  path: string
  name: string
  size: number
  durationMs: number
}

export type ModelInfo = {
  id: string
  name: string
  fileName: string
  url: string
  sizeBytes: number
  description: string
  downloaded: boolean
  path: string
}

export type TranscriptSegment = {
  id: string
  startMs: number
  endMs: number
  text: string
  speaker?: string
}

export type TranscriptSession = {
  id: string
  sourcePath: string
  sourceName: string
  createdAt: string
  updatedAt: string
  modelId: string
  modelName: string
  engineId: string
  original: TranscriptSegment[] | null
  edited: TranscriptSegment[] | null
}

export type ProgressEvent = {
  jobId: string
  kind: string
  progress: number
  message: string
}

export type TranscriptionCompleteEvent = {
  jobId: string
  session: TranscriptSession
}

export type TranscriptionErrorEvent = {
  jobId: string
  error: string
}

export type TranscriptionCanceledEvent = {
  jobId: string
}

export type ModelDownloadFailureEvent = {
  modelId: string
  error?: string
}
