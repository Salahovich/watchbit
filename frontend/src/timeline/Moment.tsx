import { useState } from 'react'
import { backend } from '../backend'
import type { Usage } from '../backend/types'
import { formatBytes, formatDay, formatLong, formatPercent, formatRate, formatTime } from '../lib/format'
import { comma, t } from '../lib/lang'
import type { PastMetric } from '../lib/page'
import { AppIcon } from '../ui/AppIcon'
import { Segments } from '../ui/Setting'
import { useAsk } from '../ui/useAsk'

const BY: Record<PastMetric, string> = { cpu: t('Processor'), memory: t('Memory'), gpu: t('GPU'), disk: t('Read, written') }
const FORMAT: Record<PastMetric, (value: number) => string> = { cpu: formatPercent, memory: formatBytes, gpu: formatPercent, disk: formatRate }
const COUNT = 8

/** What the apps did at the chosen time. */
export function Moment({ from, to }: { from: number; to: number }) {
  const [by, setBy] = useState<PastMetric>('cpu')
  const { answer } = useAsk(() => backend.moment(from, to), `${from} ${to}`)
  const list = (answer ?? []).filter((app) => app[by] > 0).sort((a, b) => b[by] - a[by]).slice(0, COUNT)
  const top = list[0]?.[by] || 1
  const today = new Date(from * 1000).toDateString() === new Date().toDateString()
  return (
    <section>
      <h2 className="section-title">
        {t('At {0}', formatTime(from * 1000, to - from < 60))}
        <small>
          {!today && formatDay(from * 1000) + comma}
          {t('for {0}', formatLong(to - from))}
        </small>
      </h2>
      <Segments label={t('Sort by')} options={BY} value={by} onChange={setBy} />
      <ul className="moment">
        {list.map((app) => (
          <Share key={app.id} app={app} part={app[by] / top} text={FORMAT[by](app[by])} />
        ))}
      </ul>
      {answer && list.length === 0 && <p className="note">{t('No app used this in a way that matters.')}</p>}
    </section>
  )
}

const Share = ({ app, part, text }: { app: Usage; part: number; text: string }) => (
  <li>
    <AppIcon id={app.id} />
    <span title={app.name}>{app.name}</span>
    <span className="number">{text}</span>
    <i style={{ scale: `${part} 1` }} />
  </li>
)
