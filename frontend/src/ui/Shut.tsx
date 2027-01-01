import { type ReactNode, useEffect, useState } from 'react'
import { MOVE } from '../lib/motion'

interface Props {
  open: boolean
  className?: string
  children: () => ReactNode
}

/** Opens and closes smoothly via CSS grid-template-rows with zero layout jump on mount. */
export function Shut({ open, className = '', children }: Props) {
  const [there, setThere] = useState(open)
  if (open && !there) setThere(true)
  useEffect(() => {
    if (open) return
    const timer = setTimeout(() => setThere(false), MOVE.duration)
    return () => clearTimeout(timer)
  }, [open])
  return (
    <div className={`shut ${className}`} data-open={open || undefined} inert={!open}>
      <div className="shut-inner">{there && children()}</div>
    </div>
  )
}
