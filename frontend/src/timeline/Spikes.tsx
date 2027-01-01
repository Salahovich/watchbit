import type { Spike } from '../backend/types'
import { formatBytes, formatLong, formatPercent, formatRate, formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { AppIcon } from '../ui/AppIcon'

const say = ({ kind, level, app }: Spike): string =>
  kind === 'cpu'
    ? t('Processor at {0}, {1} from this app', formatPercent(level), formatPercent(app.cpu))
    : kind === 'disk'
      ? t('Disk at {0}, this app read and wrote the most, {1}', formatPercent(level), formatRate(app.disk))
      : t('Memory at {0}, {1} in this app', formatPercent(level), formatBytes(app.memory))

/** The times when something was at its limit, and who was to blame. */
export function Spikes({ spikes, chosen, onChoose }: { spikes: Spike[]; chosen?: { from: number; to: number }; onChoose: (spike: Spike) => void }) {
  return (
    <section>
      <h2 className="section-title">{t('What slowed it down')}</h2>
      {spikes.length === 0 && <p className="note">{t('Nothing did. Processor, disk and memory always had room.')}</p>}
      <ul className="spikes">
        {spikes.map((spike) => (
          <li key={`${spike.kind}${spike.from}`}>
            <button className="row" aria-pressed={chosen?.from === spike.from && chosen.to === spike.to} onClick={() => onChoose(spike)}>
              <AppIcon id={spike.app.id} size={24} />
              <span className="row-text">
                <h3>{spike.app.name}</h3>
                <p>{say(spike)}</p>
              </span>
              <span className="quiet">
                {formatWhen(spike.from * 1000)}
                <br />
                {formatLong(spike.to - spike.from)}
              </span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}
