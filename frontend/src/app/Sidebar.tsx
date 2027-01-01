import { Activity, ChartNoAxesColumn, Gauge, History, LayoutGrid, Power, Settings, Sparkles } from 'lucide-react'
import { type ReactNode, useContext, useRef } from 'react'
import type { AppState, Load, UpdateStatus } from '../backend/types'
import { isolate, t } from '../lib/lang'
import { partOf, textOf, wholeOf } from '../lib/load'
import type { Metric, Page } from '../lib/page'
import { Logo } from '../ui/Logo'
import { METRICS, PAIRS } from '../ui/metrics'
import { Units } from '../ui/Units'
import { useSlidingMark } from '../ui/useSlidingMark'

interface Props {
  state: AppState
  page: Page
  onPage: (page: Page) => void
  update?: UpdateStatus
  onUpdate: () => void
}

export function Sidebar({ state: { live, machine }, page, onPage, update, onUpdate }: Props) {
  const sidebar = useRef<HTMLElement>(null)
  useSlidingMark(sidebar, page)
  const entry = (to: Page, name: string, icon: ReactNode, count?: string) => (
    <button className="view" aria-current={page === to || undefined} onClick={() => onPage(to)}>
      {icon}
      <span className="view-name">{name}</span>
      {count && <span className="view-count">{count}</span>}
    </button>
  )
  const { percent } = useContext(Units)
  const { now } = live
  const whole = wholeOf(live, machine)
  const text = (key: keyof Load, value: number): string => textOf(key, value, whole, percent)
  return (
    <aside ref={sidebar} className="sidebar">
      <div className="sidebar-inner">
        <div className="titlebar sidebar-title">
          <Logo size={20} />
          <span className="wordmark">Watchbit</span>
        </div>
        <div className="views">
          <nav aria-label={t('Pages')} data-marks>
            {entry('overview', t('Overview'), <LayoutGrid size={16} aria-hidden />)}
            {entry('apps', t('Apps'), <Activity size={16} aria-hidden />, live.apps.length ? String(live.apps.length) : undefined)}
            {entry('timeline', t('Timeline'), <History size={16} aria-hidden />)}
            {entry('network', t('Network'), <ChartNoAxesColumn size={16} aria-hidden />)}
            {entry('startup', t('Startup'), <Power size={16} aria-hidden />)}
            {entry('advanced', t('Advanced'), <Gauge size={16} aria-hidden />)}
          </nav>
        </div>
        {/* Always in sight, whatever page is open. */}
        <dl className="pulse">
          <Meter metric="cpu" value={now.cpu} text={text('cpu', now.cpu)} />
          <Meter metric="memory" value={partOf('memory', now.memory, whole)} text={text('memory', now.memory)} />
          <Meter metric="gpu" value={now.gpu} text={text('gpu', now.gpu)} />
          <Meter metric="disk" value={now.disk} text={percent ? text('gpu', now.disk) : text('disk', now.read + now.wrote)} />
          <Meter
            metric="network"
            text={PAIRS.network!.map(({ key, name, icon: Icon }) => (
              <span key={key} title={name}>
                <Icon size={12} aria-label={name} />
                {text(key, key === 'down' ? now.down : now.up)}
              </span>
            ))}
          />
        </dl>
        <nav className="sidebar-end" aria-label={t('Application')} data-marks>
          {update?.ready && update.version && (
            <button type="button" className="view view-update" onClick={onUpdate}>
              <Sparkles size={16} aria-hidden />
              <span className="view-name">{t('Update ready')}</span>
              <span className="view-count">{isolate(update.version)}</span>
            </button>
          )}
          {entry('settings', t('Settings'), <Settings size={16} aria-hidden />)}
        </nav>
      </div>
    </aside>
  )
}

function Meter({ metric, value, text }: { metric: Metric; value?: number; text: ReactNode }) {
  const { name, icon: Icon } = METRICS[metric]
  return (
    <div data-high={value !== undefined && value >= 90 ? true : undefined}>
      <dt title={name}>
        <Icon size={14} aria-hidden={value !== undefined} aria-label={name} />
        {value !== undefined && name}
      </dt>
      <dd>{text}</dd>
      {value !== undefined && (
        <span className="pulse-bar" aria-hidden>
          <i style={{ scale: `${Math.min(1, value / 100)} 1` }} />
        </span>
      )}
    </div>
  )
}
