import { useEffect, useState } from 'react'

/** A number that changes now and then, to ask for something again. It stands still while nobody can see the page. */
export function usePulse(seconds: number, on = true): number {
  const [pulse, setPulse] = useState(0)
  useEffect(() => {
    if (!on) return
    const clock = setInterval(() => document.hidden || setPulse((now) => now + 1), seconds * 1000)
    return () => clearInterval(clock)
  }, [seconds, on])
  return pulse
}
