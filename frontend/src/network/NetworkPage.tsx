import { useState } from 'react'
import { backend } from '../backend'
import type { Settings, Span } from '../backend/types'
import { Bars } from '../charts/Bars'
import { formatBytes } from '../lib/format'
import { t } from '../lib/lang'
import { AppIcon } from '../ui/AppIcon'
import { Nothing } from '../ui/Nothing'
import { Segments } from '../ui/Setting'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'
import { usePulse } from '../ui/usePulse'
import { PlanCard } from './PlanCard'

const SPANS: Record<Span, string> = { day: t('Today'), week: t('7 days'), month: t('30 days'), plan: t('This plan') }
const COUNT = 12

export function NetworkPage({ settings, onSettings }: { settings: Settings; onSettings: () => void }) {
  const [span, setSpan] = useState<Span>('month')
  const [all, setAll] = useState(false)
  const pulse = usePulse(60)
  const key = `${span} ${pulse} ${settings.planGB} ${settings.renewalDay}`
  // The answers know what they are for, because the one for the last choice is shown until the next is there.
  const { answer } = useAsk(async () => ({ span, ...(await backend.network(span)) }), key)
  const { answer: who } = useAsk(async () => ({ span, apps: await backend.networkApps(span) }), key)
  const steps = answer?.steps ?? []
  const [down, up] = [steps.reduce((sum, step) => sum + step.down, 0), steps.reduce((sum, step) => sum + step.up, 0)]
  const top = who?.apps[0] ? who.apps[0].down + who.apps[0].up : 1
  return (
    <>
      <Titlebar title={t('Network')} />
      <div className="scroll">
        <div className="page">
          <div className="tools">
            <Segments label={t('Time')} options={SPANS} value={span} onChange={setSpan} />
            <span className="tools-end">{t('Only this computer')}</span>
          </div>
          {answer?.offline && <Nothing title={t('No connection')}>{t('Windows tells what was used once there is a network again.')}</Nothing>}
          {!answer && <Nothing title={t('Asking Windows…')}>{t('The first time takes some seconds.')}</Nothing>}
          {answer && !answer.offline && (
            <div className="asked" data-old={answer.span !== span || undefined}>
              <PlanCard plan={answer.plan} onSettings={onSettings} />
              <section className="plain">
                <div className="total">
                  <strong>{formatBytes(down + up)}</strong>
                  <span>{t('{0} down, {1} up', formatBytes(down), formatBytes(up))}</span>
                </div>
                <Bars steps={steps} hours={answer.hours} />
              </section>
            </div>
          )}
          {answer && !answer.offline && (
            <section className="plain asked" data-old={who?.span !== span || undefined}>
              <h2 className="section-title">{t('Who has used it')}</h2>
              {!who && <p className="note">{t('Asking Windows…')}</p>}
              <ul className="moment moment-wide">
                {(all ? who?.apps : who?.apps.slice(0, COUNT))?.map((app) => (
                  <li key={app.id}>
                    <AppIcon id={app.id} />
                    <span title={app.id}>{app.name}</span>
                    <span className="number" title={t('{0} down, {1} up', formatBytes(app.down), formatBytes(app.up))}>
                      {formatBytes(app.down + app.up)}
                    </span>
                    <i style={{ scale: `${(app.down + app.up) / top} 1` }} />
                  </li>
                ))}
              </ul>
              {who && who.apps.length > COUNT && (
                <button className="text-button" onClick={() => setAll(!all)}>
                  {all ? t('Show less') : t('Show all {0}', who.apps.length)}
                </button>
              )}
            </section>
          )}
        </div>
      </div>
    </>
  )
}
