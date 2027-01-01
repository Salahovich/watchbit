import { useEffect, useState } from 'react'
import { backend } from '../backend'
import type { AppState } from '../backend/types'
import { advance } from '../lib/live'

/** The state of the engine, with a new look at the computer every second. */
export function useAppState(): AppState | undefined {
  const [state, setState] = useState<AppState>()
  useEffect(() => {
    const stops = [backend.onState(setState), backend.onLive((live) => setState((now) => now && advance(now, live)))]
    void backend.state().then(setState)
    return () => stops.forEach((stop) => stop())
  }, [])
  return state
}
