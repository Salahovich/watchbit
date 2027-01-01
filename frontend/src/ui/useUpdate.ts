import { useEffect, useState } from 'react'
import { backend } from '../backend'
import type { UpdateStatus } from '../backend/types'

// Kept in module scope so switching to Settings -> About renders immediately without layout shift.
let cached: UpdateStatus | undefined

/** Subscribes to the updater state machine and caches the newest status. */
export function useUpdate(): UpdateStatus | undefined {
  const [status, setStatus] = useState<UpdateStatus | undefined>(cached)
  useEffect(() => {
    let active = true
    const keep = (next: UpdateStatus): void => {
      cached = next
      if (active) setStatus(next)
    }
    const off = backend.onUpdate(keep)
    void backend.update().then(keep).catch(() => {})
    return () => {
      active = false
      off()
    }
  }, [])
  return status
}
