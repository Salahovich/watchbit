import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import type { Level } from '../lib/load'

interface CardProps {
  icon: LucideIcon
  title: string
  /** What belongs next to the title. */
  side?: ReactNode
  wide?: boolean
  children: ReactNode
}

/** One subject of the page. */
export function Card({ icon: Icon, title, side, wide, children }: CardProps) {
  return (
    <section className="card" data-wide={wide}>
      <h2>
        <Icon size={16} aria-hidden />
        {title}
        {side}
      </h2>
      {children}
    </section>
  )
}

interface FactProps {
  icon?: LucideIcon
  name: string
  note: string
  value: ReactNode
  level?: Level
  /** How much of the bar is full, from 0 to 1. Without it there is no bar. */
  part?: number
}

/** One thing that is good to know: what it is, what it means, and its value. */
export function Fact({ icon: Icon, name, note, value, level, part }: FactProps) {
  return (
    <div className="fact" data-level={level}>
      {Icon && <Icon size={16} aria-hidden />}
      <div>
        <h3>{name}</h3>
        {note && <p>{note}</p>}
      </div>
      <strong>{value}</strong>
      {part !== undefined && (
        <span className="level-bar" aria-hidden>
          <i style={{ scale: `${Math.min(1, Math.max(0, part))} 1` }} />
        </span>
      )}
    </div>
  )
}
