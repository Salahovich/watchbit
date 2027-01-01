import { type LucideIcon, Thermometer, Timer } from 'lucide-react'
import { type ReactNode, useContext } from 'react'
import type { AppState, Heats, Load } from '../backend/types'
import { type Line, Trend } from '../charts/Trend'
import { roundUp } from '../lib/chart'
import { formatBytes, formatDelay, formatHeat, formatLink, formatPercent, formatRate } from '../lib/format'
import { heatLevel, heatText } from '../lib/heat'
import { isolate, t } from '../lib/lang'
import { partOf, textOf, wholeOf } from '../lib/load'
import type { Metric, Page } from '../lib/page'
import { METRICS, PAIRS } from '../ui/metrics'
import { Units } from '../ui/Units'

interface Props {
  state: AppState
  onApps: (by: Metric) => void
  onPage: (page: Page) => void
}

/** Everything that can be the reason for a slow computer, with its last minute and a half. */
export function Tiles({ state: { live, points, machine }, onApps, onPage }: Props) {
  const { percent } = useContext(Units)
  const { now, memoryAll, gpuMemory, disks, heats, ping, free, system } = live
  const whole = wholeOf(live, machine)
  const fastest = roundUp(Math.max(64 * 1024, ...points.map(({ down, up }) => Math.max(down, up))), true)
  const busiest = disks.reduce<(typeof disks)[number] | undefined>((best, disk) => (!best || disk.busy > best.busy ? disk : best), undefined)
  const text = (key: keyof Load, value: number, parts = percent): string => textOf(key, value, whole, parts)
  const memoryText = (value: number): string => text('memory', value)
  const rateText = (value: number): string => text('down', value)
  return (
    <section className="tiles-room" aria-label={t('Right now')}>
      <div className="tiles">
        <Tile
          metric="cpu" value={formatPercent(now.cpu)} note={machine.processor} onClick={() => onApps('cpu')}
          side={<Hot part="cpu" heats={heats} />}
          chart={<Trend points={points} lines={[{ of: ({ cpu }) => cpu }]} top={100} format={formatPercent} height={84} />}
        />
        <Tile
          metric="memory" value={memoryText(now.memory)} onClick={() => onApps('memory')}
          note={percent ? t('{0} of {1}', formatBytes(now.memory), formatBytes(memoryAll)) : t('{0} of {1}', formatPercent(partOf('memory', now.memory, whole)), formatBytes(memoryAll))}
          chart={<Trend points={points} lines={[{ of: ({ memory }) => memory }]} top={memoryAll || 1} format={memoryText} height={84} />}
        />
        <Tile
          metric="gpu" name={t('Graphics card')} value={formatPercent(now.gpu)} onClick={() => onApps('gpu')}
          note={[machine.graphicsMemory > 0 && t('{0} VRAM', percent ? text('gpuMemory', gpuMemory) : formatBytes(gpuMemory)), machine.graphics ? isolate(machine.graphics) : t('No graphics card')].filter(Boolean).join(' · ')}
          side={<Hot part="gpu" heats={heats} />}
          chart={<Trend points={points} lines={[{ of: ({ gpu }) => gpu }]} top={100} format={formatPercent} height={60} />}
        />
        <Tile
          metric="disk" name={disks.length > 1 && busiest ? t('Disk {0}', busiest.letters) : undefined} value={formatPercent(now.disk)} onClick={() => onApps('disk')}
          note={free > 0 ? [t('{0} free on {1}', formatBytes(free), system), busiest && isolate(busiest.name)].filter(Boolean).join(' · ') : (busiest?.name ?? '')}
          side={
            <>
              <Hot part="disk" heats={heats} />
              <Both metric="disk" texts={[formatRate(now.read), formatRate(now.wrote)]} />
            </>
          }
          chart={<Trend points={points} lines={[{ of: ({ disk }) => disk }]} top={100} format={formatPercent} height={60} />}
        />
        <Tile
          metric="network" onClick={() => onPage('network')}
          value={<Both metric="network" texts={[rateText(now.down), rateText(now.up)]} />}
          side={ping !== 0 && <Small icon={Timer} name={t('How long the internet takes to answer')} text={formatDelay(ping)} />}
          note={live.link > 0 ? t('{0} connection', formatLink(live.link)) : t('No connection')}
          chart={<Trend points={points} lines={NETWORK} top={fastest} format={rateText} height={60} />}
        />
      </div>
    </section>
  )
}

const NETWORK: Line[] = [
  { name: t('down'), of: ({ down }) => down },
  { name: t('up'), of: ({ up }) => up },
]

function Small({ icon: Icon, name, text, level }: { icon: LucideIcon; name: string; text: string; level?: string }) {
  return (
    <span title={name} data-level={level}>
      <Icon size={13} aria-label={name} />
      {text}
    </span>
  )
}

/** How hot a part is, when it is known. */
const Hot = ({ part, heats }: { part: keyof Heats; heats: Heats }) =>
  heats[part] > 0 && <Small icon={Thermometer} name={heatText(part, heats[part])} text={formatHeat(heats[part])} level={heatLevel(part, heats[part])} />

/** Two directions, each with its icon. */
const Both = ({ metric, texts }: { metric: Metric; texts: string[] }) =>
  PAIRS[metric]!.map(({ key, name, icon: Icon }, i) => (
    <span key={key} className="way" data-series={metric === 'network' ? i + 1 : undefined} title={name}>
      <Icon size={metric === 'network' ? 18 : 13} aria-label={name} />
      {texts[i]}
    </span>
  ))

function Tile({ metric, name, value, side, note, chart, onClick }: { metric: Metric; name?: string; value: ReactNode; side?: ReactNode; note: string; chart: ReactNode; onClick: () => void }) {
  const { name: usual, icon: Icon } = METRICS[metric]
  return (
    <div className="tile" data-metric={metric}>
      <button onClick={onClick}>
        <h3>
          <Icon size={15} aria-hidden />
          <span className="tile-name">{name ?? usual}</span>
          <span className="tile-side">{side}</span>
        </h3>
        <strong>{value}</strong>
        <span title={note}>{note}</span>
      </button>
      {chart}
    </div>
  )
}
