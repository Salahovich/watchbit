import { useCallback, useEffect, useMemo, useState } from 'react'

const NARROW = 'narrow'
/** Below this, the page needs the room more than the names in the sidebar do. */
const small = matchMedia('(max-width: 860px)')

/** Whether only the icons of the sidebar are shown. A small window has its own answer, which is not kept. */
export function useSidebar(): { narrow: boolean; toggle: () => void } {
  const [chosen, setChosen] = useState(() => localStorage.getItem(NARROW) === 'yes')
  const [tight, setTight] = useState(small.matches)
  const [anyway, setAnyway] = useState(false)
  useEffect(() => {
    const change = (): void => {
      setTight(small.matches)
      setAnyway(false)
    }
    small.addEventListener('change', change)
    return () => small.removeEventListener('change', change)
  }, [])

  const toggle = useCallback(() => {
    if (small.matches) return setAnyway((now) => !now)
    setChosen((now) => {
      localStorage.setItem(NARROW, now ? 'no' : 'yes')
      return !now
    })
  }, [])
  useEffect(() => {
    const keyDown = (event: KeyboardEvent): void => {
      if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'b') return
      event.preventDefault()
      toggle()
    }
    window.addEventListener('keydown', keyDown)
    return () => window.removeEventListener('keydown', keyDown)
  }, [toggle])

  const narrow = tight ? !anyway : chosen
  return useMemo(() => ({ narrow, toggle }), [narrow, toggle])
}
