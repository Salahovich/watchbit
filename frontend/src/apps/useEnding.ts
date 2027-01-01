import { useCallback, useState } from 'react'
import { backend } from '../backend'
import { t } from '../lib/lang'
import { runAllowed } from '../ui/Permission'

/** How long an app may take to be gone. After that it has started again, or it did not end. */
const PATIENCE = 4000

/** Ends apps, and knows which ones are on their way out. */
export function useEnding() {
  const [ending, setEnding] = useState<ReadonlySet<string>>(new Set())
  const end = useCallback(async (id: string, name: string) => {
    const forget = (): void => setEnding((now) => new Set([...now].filter((one) => one !== id)))
    setEnding((now) => new Set([...now, id]))
    if (await runAllowed(t('{0} runs with the rights of an administrator, so only one can end it.', name), (admin) => backend.end(id, admin))) setTimeout(forget, PATIENCE)
    else forget()
  }, [])
  return { ending, end }
}
