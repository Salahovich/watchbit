import { useRef, useState } from 'react'

interface Named {
  id: string
}

/** How long an order stays, so that one can read it. */
const PAUSE = 3000

/**
 * Sorts a list that changes every second, but only now and then, and never while the pointer
 * is on it. Otherwise the row that somebody wants to click would jump away.
 */
export function useSteady<Item extends Named>(items: Item[], compare: (a: Item, b: Item) => number, key: string) {
  const [held, setHeld] = useState(false)
  const last = useRef({ key: '', at: 0, places: new Map<string, number>() })
  const now = performance.now()
  if (last.current.key !== key || last.current.places.size === 0 || (!held && now - last.current.at > PAUSE)) {
    const places = new Map([...items].sort(compare).map(({ id }, place) => [id, place]))
    last.current = { key, at: now, places }
  }
  const { places } = last.current
  // What is new goes to the end until the next time.
  const order = [...items].sort((a, b) => (places.get(a.id) ?? 1e9) - (places.get(b.id) ?? 1e9) || compare(a, b))
  return { order, hold: { onPointerEnter: () => setHeld(true), onPointerLeave: () => setHeld(false) } }
}
