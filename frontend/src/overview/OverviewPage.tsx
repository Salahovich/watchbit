import { ChartNoAxesColumn, CircleCheck, Flame, HardDrive, MemoryStick, Thermometer, TriangleAlert, X } from 'lucide-react'
import { backend } from '../backend'
import type { Alert, AppState } from '../backend/types'
import { t } from '../lib/lang'
import type { Metric, Page } from '../lib/page'
import { verdictOf } from '../lib/verdict'
import { run } from '../ui/run'
import { Titlebar } from '../ui/Titlebar'
import { UnitsSwitch } from '../ui/Units'
import { Heavy } from './Heavy'
import { Tiles } from './Tiles'

interface Props {
  state: AppState
  onPage: (page: Page) => void
  /** Opens the list of apps, sorted by something, with one of them open. */
  onApps: (by: Metric, app?: string) => void
}

export function OverviewPage({ state, onPage, onApps }: Props) {
  const verdict = verdictOf(state)
  const Mood = verdict.mood === 'calm' ? CircleCheck : verdict.mood === 'busy' ? Flame : MemoryStick
  const ready = state.points.length > 0
  return (
    <>
      <Titlebar title={t('Overview')}>
        <UnitsSwitch />
      </Titlebar>
      <div className="scroll">
        <div className="page">
          <div className="headline mood" data-mood={verdict.mood}>
            <Mood size={30} strokeWidth={1.8} aria-hidden />
            <div>
              <h2>{ready ? verdict.title : t('Taking a first look…')}</h2>
              <p>{ready ? verdict.detail : t('This takes a few seconds.')}</p>
            </div>
            {ready && verdict.mood !== 'calm' && verdict.app && (
              <button className="button" onClick={() => onApps(verdict.metric, verdict.app!.id)}>
                {t('Show {0}', verdict.app.name)}
              </button>
            )}
          </div>
          <Alerts alerts={state.alerts} onPage={onPage} onApps={onApps} />
          <Tiles state={state} onApps={onApps} onPage={onPage} />
          <Heavy state={state} onApps={onApps} />
        </div>
      </div>
    </>
  )
}

const ICONS = { plan: ChartNoAxesColumn, leak: TriangleAlert, disk: TriangleAlert, room: HardDrive, heat: Thermometer }

function Alerts({ alerts, onPage, onApps }: { alerts: Alert[] } & Omit<Props, 'state'>) {
  if (!alerts.length) return null
  return (
    <div className="alerts">
      {alerts.map(({ id, kind, title, detail, app }) => {
        const Icon = ICONS[kind]
        return (
          <div key={id} className="alert" role="status">
            <Icon size={18} aria-hidden />
            <div className="alert-text">
              <strong>{title}</strong>
              <span>{detail}</span>
            </div>
            <button className="text-button" onClick={() => (kind === 'leak' ? onApps('memory', app) : onPage(kind === 'plan' ? 'network' : 'advanced'))}>
              {t('Show')}
            </button>
            <button className="icon-button" aria-label={t('Close')} title={t('Close')} onClick={() => void run(() => backend.dismissAlert(id))}>
              <X size={16} />
            </button>
          </div>
        )
      })}
    </div>
  )
}
