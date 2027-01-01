import { ChevronRight, Leaf } from 'lucide-react'
import { useRef } from 'react'
import type { App } from '../backend/types'
import { t } from '../lib/lang'
import type { Whole } from '../lib/load'
import type { Sort } from '../lib/page'
import { AppIcon } from '../ui/AppIcon'
import { Cell } from '../ui/Cell'
import { METRIC_KEYS } from '../ui/metrics'
import { Shut } from '../ui/Shut'
import { useFarewell } from '../ui/useLeaving'
import { AppDetails } from './AppDetails'

interface Props {
  app: App
  by: Sort['by']
  whole: Whole
  self: boolean
  open: boolean
  /** Somebody has ended it, and it is not gone yet. */
  ending: boolean
  leaving: boolean
  onToggle: () => void
  onEnd: () => void
}

export function AppRow({ app, by, whole, self, open, ending, leaving, onToggle, onEnd }: Props) {
  const row = useRef<HTMLDivElement>(null)
  useFarewell(row, leaving)
  const { id, name, processes, calm } = app
  return (
    <div ref={row} className="row app-row" data-open={open || undefined} data-ending={ending || undefined} inert={leaving || ending}>
      <button className="app-line" role="row" aria-expanded={open} onClick={onToggle}>
        <span className="app-name" role="cell">
          <ChevronRight size={14} aria-hidden />
          <AppIcon id={id} />
          <span title={name}>{name}</span>
          {processes > 1 && <small>{processes}</small>}
          {self && <small className="tag">{t('this app')}</small>}
          {ending && <small className="tag tag-red">{t('ending')}</small>}
          {calm && <Leaf size={14} className="leaf" aria-label={t('Efficiency mode')} />}
        </span>
        {METRIC_KEYS.map((metric) => (
          <Cell key={metric} metric={metric} load={app} whole={whole} by={metric === by} />
        ))}
      </button>
      <Shut open={open && !leaving}>{() => <AppDetails app={app} whole={whole} onEnd={onEnd} />}</Shut>
    </div>
  )
}
