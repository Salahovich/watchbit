import { CircleCheck, CircleHelp, Database, TriangleAlert } from 'lucide-react'
import type { Advanced, DiskHealth } from '../backend/types'
import { formatBytes, formatHeat } from '../lib/format'
import { isolate, t } from '../lib/lang'
import { Card } from './Card'

/** How long the disks will last, and how much room is left. */
export function Storage({ disks, volumes }: Pick<Advanced, 'disks' | 'volumes'>) {
  return (
    <Card icon={Database} title={t('Storage')}>
      {disks.map((disk) => (
        <div key={`${disk.name} ${disk.letters}`} className="disk">
          <Health disk={disk} />
          {volumes
            .filter(({ letter }) => disk.letters.split(' ').includes(letter))
            .map(({ letter, name, free, size }) => (
              <div key={letter} className="volume" data-level={free / size < 0.05 ? 'high' : free / size < 0.1 ? 'mid' : 'low'}>
                <span>
                  <b>{isolate(letter)}</b> {isolate(name)}
                </span>
                <span className="number">{t('{0} free of {1}', formatBytes(free), formatBytes(size))}</span>
                <span className="level-bar" aria-hidden>
                  <i style={{ scale: `${1 - free / size} 1` }} />
                </span>
              </div>
            ))}
        </div>
      ))}
    </Card>
  )
}

function Health({ disk: { name, heat, worn, tells, failing, spins } }: { disk: DiskHealth }) {
  const Icon = failing ? TriangleAlert : tells ? CircleCheck : CircleHelp
  const text = failing
    ? t('Failing. Copy what you need to another disk now.')
    : tells
      ? t('Healthy, with {0} of its life left', `${Math.max(0, 100 - worn)}%`)
      : spins
        ? t('A hard disk, which does not say how long it will last')
        : t('It does not say how long it will last')
  return (
    <div className="fact" data-health={failing ? 'bad' : tells ? 'good' : undefined}>
      <Icon size={16} aria-hidden />
      <div>
        <h3>{name}</h3>
        <p>{text}</p>
      </div>
      {heat > 0 && <strong>{formatHeat(heat)}</strong>}
    </div>
  )
}
