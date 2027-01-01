import { ArrowDown, ArrowUp, Search } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import type { App, AppState } from '../backend/types'
import { many, t } from '../lib/lang'
import { bySort, turned } from '../lib/live'
import { wholeOf } from '../lib/load'
import type { Sort } from '../lib/page'
import { METRIC_KEYS, METRICS } from '../ui/metrics'
import { Nothing } from '../ui/Nothing'
import { Titlebar } from '../ui/Titlebar'
import { UnitsSwitch } from '../ui/Units'
import { useLeaving } from '../ui/useLeaving'
import { useSteady } from '../ui/useSteady'
import { AppRow } from './AppRow'
import { EndDialog } from './EndDialog'
import { type Kind, Kinds } from './Kinds'
import { useEnding } from './useEnding'

interface Props {
  state: AppState
  sort: Sort
  onSort: (sort: Sort) => void
  open?: string
  onOpen: (app?: string) => void
}

export function AppsPage({ state: { live, self, machine }, sort, onSort, open, onOpen }: Props) {
  const [kind, setKind] = useState<Kind>('all')
  const [text, setText] = useState('')
  const [asked, setAsked] = useState<App>()
  const { ending, end } = useEnding()
  const list = useRef<HTMLDivElement>(null)
  const wanted = text.trim().toLowerCase()
  const { all, leaving } = useLeaving(live.apps)
  const { order, hold } = useSteady(all, bySort(sort), `${sort.by} ${sort.up}`)
  const shown = order.filter((app) => (kind === 'all' || app.kind === kind) && (!wanted || app.name.toLowerCase().includes(wanted) || app.id.includes(wanted)))
  const here = shown.filter(({ id }) => !leaving.has(id))
  const whole = wholeOf(live, machine)
  // Somebody who comes from another page wants to see this one.
  useEffect(() => {
    list.current?.querySelector('[data-open]')?.scrollIntoView({ block: 'center' })
  }, [])
  return (
    <>
      <Titlebar title={t('Apps')}>
        <UnitsSwitch />
      </Titlebar>
      <div className="scroll">
        <div className="page">
          <Kinds live={live} whole={whole} value={kind} onChange={setKind} />
          <div className="tools">
            <label className="box search-box">
              <Search size={15} aria-hidden />
              <input type="text" placeholder={t('Search')} aria-label={t('Search')} spellCheck={false} value={text} onChange={(event) => setText(event.target.value)} />
            </label>
            <span className="tools-end">{t('{0}, {1}', many(here.length, '{0} app', '{0} apps'), many(here.reduce((sum, { processes }) => sum + processes, 0), '{0} process', '{0} processes'))}</span>
          </div>
          <div ref={list} className="app-list" role="table" {...hold}>
            <div className="app-line app-heads" role="row">
              <Head name={t('Name')} by="name" sort={sort} onSort={onSort} />
              {METRIC_KEYS.map((key) => (
                <Head key={key} name={METRICS[key].name} note={METRICS[key].note} by={key} sort={sort} onSort={onSort} />
              ))}
            </div>
            {shown.map((app) => (
              <AppRow
                key={app.id}
                {...{ app, whole }}
                by={sort.by}
                self={app.id === self}
                open={app.id === open}
                ending={ending.has(app.id)}
                leaving={leaving.has(app.id)}
                onToggle={() => onOpen(app.id === open ? undefined : app.id)}
                onEnd={() => setAsked(app)}
              />
            ))}
            {shown.length === 0 && live.apps.length > 0 && <Nothing title={t('Nothing found')}>{t('No app that runs now fits.')}</Nothing>}
          </div>
        </div>
      </div>
      {asked && <EndDialog app={asked} onEnd={() => void end(asked.id, asked.name)} onClose={() => setAsked(undefined)} />}
    </>
  )
}

/** The name of a column. A click sorts by it, and another click turns the order around. */
function Head({ name, note, by, sort, onSort }: { name: string; note?: string; by: Sort['by']; sort: Sort; onSort: (sort: Sort) => void }) {
  const Arrow = sort.up ? ArrowUp : ArrowDown
  return (
    <button role="columnheader" title={note} aria-sort={by !== sort.by ? undefined : sort.up ? 'ascending' : 'descending'} onClick={() => onSort(turned(sort, by))}>
      {by === sort.by && <Arrow size={13} aria-hidden />}
      {name}
    </button>
  )
}
