import { type RefObject, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { still } from '../lib/motion'

/** How long something that has ended stays to be seen leaving. */
const FAREWELL = 620

interface Named {
  id: string
}

/** Keeps what is gone from a list for a moment, so that it can leave instead of vanish. */
export function useLeaving<Item extends Named>(items: Item[]): { all: Item[]; leaving: Map<string, Item> } {
  const [, redraw] = useState(0)
  const last = useRef({ items, leaving: new Map<string, Item>() })
  if (last.current.items !== items) {
    const here = new Set(items.map(({ id }) => id))
    const leaving = new Map([...last.current.leaving].filter(([id]) => !here.has(id)))
    if (!still.matches) for (const item of last.current.items) if (!here.has(item.id)) leaving.set(item.id, item)
    last.current = { items, leaving }
  }
  const { leaving } = last.current
  const names = [...leaving.keys()].join()
  useEffect(() => {
    if (!names) return
    const timer = setTimeout(() => {
      for (const id of names.split(',')) last.current.leaving.delete(id)
      redraw((n) => n + 1)
    }, FAREWELL)
    return () => clearTimeout(timer)
  }, [names])
  return { all: leaving.size ? [...items, ...leaving.values()] : items, leaving }
}

/** Lets a row slide out, and then closes the gap. */
export function useFarewell(row: RefObject<HTMLElement | null>, leaving: boolean): void {
  useLayoutEffect(() => {
    const element = row.current
    if (!leaving || !element || still.matches) return
    const height = `${element.offsetHeight}px`
    element.style.overflow = 'hidden'
    element.style.minHeight = '0'
    const motion = element.animate(
      [
        { height, opacity: 1, translate: '0', filter: 'none' },
        { height, opacity: 0, translate: 'calc(28px * var(--way))', filter: 'blur(3px)', offset: 0.5, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' },
        { height: '0', opacity: 0, translate: 'calc(28px * var(--way))', filter: 'blur(3px)' },
      ],
      { duration: FAREWELL, easing: 'cubic-bezier(0.4, 0, 1, 1)', fill: 'forwards' },
    )
    return () => {
      motion.cancel()
      element.style.overflow = element.style.minHeight = ''
    }
  }, [row, leaving])
}
