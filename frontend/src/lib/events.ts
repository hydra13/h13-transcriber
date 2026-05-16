import { EventsOn } from '../../wailsjs/runtime/runtime'

export function onWailsEvent<T>(name: string, handler: (payload: T) => void): () => void {
  try {
    const unsubscribe = EventsOn(name, (payload: T) => handler(payload))
    return () => unsubscribe()
  } catch {
    return () => undefined
  }
}
