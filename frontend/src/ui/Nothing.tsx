import type { ReactNode } from 'react'

/** An empty page says what to do. */
export function Nothing({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="nothing">
      <h2>{title}</h2>
      {children && <div>{children}</div>}
    </div>
  )
}
