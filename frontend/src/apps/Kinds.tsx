import { AppWindow, Cog, Layers, type LucideIcon, Moon } from 'lucide-react'
import { useContext } from 'react'
import type { App, AppKind, Live, Load } from '../backend/types'
import { comma, many, t } from '../lib/lang'
import { levelOf, sumOf, textOf, type Whole } from '../lib/load'
import { METRIC_KEYS, METRICS, PAIRS } from '../ui/metrics'
import { Units } from '../ui/Units'

export type Kind = AppKind | 'all'

const KINDS: Record<Kind, { name: string; icon: LucideIcon }> = {
  all: { name: t('All apps'), icon: Layers },
  app: { name: t('With a window'), icon: AppWindow },
  background: { name: t('Background'), icon: Moon },
  windows: { name: t('Windows'), icon: Cog },
}

/** One card for each kind of app, with all that these apps use together. It also chooses what the list shows. */
export function Kinds({ live, whole, value, onChange }: { live: Live; whole: Whole; value: Kind; onChange: (kind: Kind) => void }) {
  return (
    <div className="kinds" role="radiogroup" aria-label={t('Show')}>
      {(Object.keys(KINDS) as Kind[]).map((kind) => {
        const { name, icon: Icon } = KINDS[kind]
        const apps = kind === 'all' ? live.apps : live.apps.filter((app) => app.kind === kind)
        return (
          <button key={kind} className="kind" role="radio" aria-checked={kind === value} onClick={() => onChange(kind)}>
            <span className="kind-name">
              <Icon size={16} aria-hidden />
              {name}
              <small title={many(apps.length, '{0} app', '{0} apps')}>{apps.length}</small>
            </span>
            <Loads load={kind === 'all' ? wholeLoad(live, apps) : sumOf(apps, live.now)} whole={whole} />
          </button>
        )
      })}
    </div>
  )
}

/** What is known of the computer itself is better than the sum of its apps, and the same as on the overview. */
function wholeLoad({ now, gpuMemory }: Live, apps: App[]): Load {
  return { ...sumOf(apps, now), cpu: now.cpu, memory: now.memory, gpu: now.gpu, gpuMemory, down: now.down, up: now.up, network: now.down + now.up }
}

function Loads({ load, whole }: { load: Load; whole: Whole }) {
  const { percent } = useContext(Units)
  return (
    <span className="kind-loads">
      {METRIC_KEYS.map((metric) => {
        const { name, icon: Icon } = METRICS[metric]
        const pair = PAIRS[metric]
        return (
          <span key={metric} className="kind-load" data-level={levelOf(metric, load[metric], whole, true)} title={pair ? `${name}: ${pair.map((one) => `${one.name} ${textOf(one.key, load[one.key], whole, percent)}`).join(comma)}` : name}>
            <Icon size={14} aria-label={name} />
            {textOf(metric, load[metric], whole, percent)}
          </span>
        )
      })}
    </span>
  )
}
