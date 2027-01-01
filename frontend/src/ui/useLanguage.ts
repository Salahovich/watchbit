import { useEffect, useRef } from 'react'
import type { Language } from '../backend/types'
import { followLanguage } from '../lib/lang'

/** The page has one language from its beginning to its end, so another one begins it again. */
export function useLanguage(language: Language | undefined): void {
  const known = useRef(false)
  useEffect(() => {
    if (!language) return
    // The first one comes from the engine, and the others from the settings.
    followLanguage(language, known.current)
    known.current = true
  }, [language])
}
