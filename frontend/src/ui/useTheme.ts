import { useLayoutEffect } from 'react'
import type { Settings } from '../backend/types'
import { still } from '../lib/motion'

type Look = Pick<Settings, 'theme' | 'palette'>

/** Where the last look is kept, so that a window does not begin in other colours before the engine has answered. */
const KEPT = 'look'

function show({ theme, palette }: Look): void {
  document.documentElement.style.colorScheme = theme === 'system' ? 'light dark' : theme
  document.documentElement.dataset.palette = palette
}

/** Shows the look of the last time. */
export function showLastLook(): void {
  try {
    const look = JSON.parse(localStorage.getItem(KEPT) ?? 'null') as Look | null
    if (look) show(look)
  } catch {
    // Then it begins with the usual one.
  }
}

/** The first look is there at once, and a change fades in. */
export function useTheme(settings: Look | undefined): void {
  const { theme, palette } = settings ?? {}
  useLayoutEffect(() => {
    if (!theme || !palette) return
    const kept = JSON.stringify({ theme, palette })
    const root = document.documentElement
    const changes = root.dataset.shown !== undefined && root.dataset.shown !== kept
    root.dataset.shown = kept
    localStorage.setItem(KEPT, kept)
    if (changes && !still.matches && !document.hidden)
      document.startViewTransition(() => show({ theme, palette })).finished.catch(() => {})
    else show({ theme, palette })
  }, [theme, palette])
}
