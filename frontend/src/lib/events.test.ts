import { describe, expect, it, vi } from 'vitest'

const eventHandlers = new Map<string, (payload: unknown) => void>()
const unsubscribe = vi.fn()
const EventsOn = vi.fn((name: string, handler: (payload: unknown) => void) => {
  eventHandlers.set(name, handler)
  return unsubscribe
})

vi.mock('../../wailsjs/runtime/runtime', () => ({
  EventsOn,
}))

describe('onWailsEvent', () => {
  it('forwards typed payloads and returns the runtime unsubscribe callback', async () => {
    const { onWailsEvent } = await import('./events')
    const handler = vi.fn()

    const dispose = onWailsEvent<{ jobId: string }>('transcription-progress', handler)
    eventHandlers.get('transcription-progress')?.({ jobId: 'job-1' })
    dispose()

    expect(EventsOn).toHaveBeenCalledWith('transcription-progress', expect.any(Function))
    expect(handler).toHaveBeenCalledWith({ jobId: 'job-1' })
    expect(unsubscribe).toHaveBeenCalledOnce()
  })

  it('returns a noop disposer when the Wails runtime is unavailable', async () => {
    EventsOn.mockImplementationOnce(() => {
      throw new Error('runtime unavailable')
    })
    const { onWailsEvent } = await import('./events')

    expect(() => onWailsEvent('transcription-progress', vi.fn())()).not.toThrow()
  })
})
