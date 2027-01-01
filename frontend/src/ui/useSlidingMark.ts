import { type RefObject, useLayoutEffect, useRef } from 'react'
import { ENTER, MOVE, still } from '../lib/motion'

/**
 * Lets the ::before highlight pill glide smoothly from the previous active item
 * to the new one, morphing both position and size from top left.
 */
export function useSlidingMark(root: RefObject<HTMLElement | null>, current: string): void {
  const last = useRef<Element>(undefined)

  useLayoutEffect(() => {
    const entry = root.current?.querySelector('[aria-current], [aria-checked="true"]') ?? undefined
    const before = last.current
    last.current = entry
    if (!entry || !before?.isConnected || entry === before || still.matches) return
    if (before.closest('[data-marks]') !== entry.closest('[data-marks]')) {
      entry.animate({ opacity: [0, 1] }, { ...ENTER, pseudoElement: '::before' })
      return
    }
    const [from, to] = [before.getBoundingClientRect(), entry.getBoundingClientRect()]
    const [x, y] = [from.x - to.x, from.y - to.y]
    const [sx, sy] = [to.width ? from.width / to.width : 1, to.height ? from.height / to.height : 1]
    if (!x && !y && sx === 1 && sy === 1) return
    entry.animate(
      { transform: [`translate(${x}px, ${y}px) scale(${sx}, ${sy})`, 'none'] },
      { ...MOVE, pseudoElement: '::before' },
    )
  }, [root, current])
}
