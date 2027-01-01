import { AppWindow, Cog } from 'lucide-react'
import { useEffect, useState } from 'react'
import { backend } from '../backend'

const known = new Map<string, string>()

/** The icon of an app, from its own file. Parts of Windows have a cogwheel. */
export function AppIcon({ id, size = 20 }: { id: string; size?: number }) {
  const [, seen] = useState('')
  const icon = known.get(id)
  useEffect(() => {
    if (known.has(id)) return
    let here = true
    // Without an icon, the usual one stays, and it is not asked for again.
    known.set(id, '')
    backend
      .icon(id)
      .then((next) => {
        known.set(id, next)
        if (here) seen(id + next.length)
      })
      .catch(() => {})
    return () => {
      here = false
    }
  }, [id])
  if (icon) return <img className="app-icon" src={icon} width={size} height={size} alt="" draggable={false} />
  const Usual = (!id.includes('\\') && !id.includes('_')) || id.includes(':\\windows\\') ? Cog : AppWindow
  return <Usual className="app-icon" size={size} strokeWidth={1.6} aria-hidden />
}
