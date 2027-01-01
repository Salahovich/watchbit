import { type RefObject, useLayoutEffect, useRef, useState } from 'react'

/** How wide an element is, so that lines are drawn in real pixels and stay sharp. */
export function useWidth<Kind extends HTMLElement>(): [RefObject<Kind | null>, number] {
  const element = useRef<Kind>(null)
  const [width, setWidth] = useState(0)
  useLayoutEffect(() => {
    const it = element.current
    if (!it) return
    setWidth(it.clientWidth)
    const watch = new ResizeObserver(() => setWidth(it.clientWidth))
    watch.observe(it)
    return () => watch.disconnect()
  }, [])
  return [element, width]
}
