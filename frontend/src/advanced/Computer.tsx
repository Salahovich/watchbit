import { BatteryMedium, MemoryStick, Microchip, Monitor, PcCase, RotateCcw } from 'lucide-react'
import type { Advanced, Live, Machine } from '../backend/types'
import { formatRunning } from '../lib/advice'
import { formatBytes, formatDay, formatPercent, formatWhen } from '../lib/format'
import { many, t } from '../lib/lang'
import { Card, Fact } from './Card'

interface Props {
  live: Live
  machine: Machine
  advanced: Advanced
}

/** Everything else that is good to know about the parts. */
export function Computer({ live: { memoryAll }, machine, advanced: { memory, screens, driver, started, battery } }: Props) {
  return (
    <Card icon={PcCase} title={t('This computer')}>
      <Fact
        icon={MemoryStick} name={t('Memory')} value={t('{0} {1}', formatBytes(memoryAll), memory.kind)}
        note={memory.speed ? t('{0} at {1} MT/s', many(memory.count, '{0} stick', '{0} sticks'), memory.speed) : ''}
      />
      {screens.map(({ width, height, rate, best }, i) => (
        <Fact
          key={i} icon={Monitor} name={screens.length > 1 ? t('Screen {0}', i + 1) : t('Screen')} value={t('{0} Hz', rate)}
          note={rate * 1.1 < best ? t('{0} × {1}, and it can do {2} Hz', width, height, best) : t('{0} × {1}, as fast as it can', width, height)}
        />
      ))}
      {driver.date > 0 && <Fact icon={Microchip} name={t('Graphics driver')} value={formatDay(driver.date)} note={t('{0} for {1}', driver.version, machine.graphics)} />}
      <Fact icon={RotateCcw} name={t('Last restart')} value={formatWhen(started)} note={t('Windows runs for {0}', formatRunning(Date.now() - started))} />
      {battery.there && (
        <Fact
          icon={BatteryMedium} name={t('Battery')} value={formatPercent(battery.level)}
          note={battery.health > 0 ? t('It holds {0}% of what it did when it was new', Math.round(battery.health)) : battery.charging ? t('It is charging') : ''}
        />
      )}
    </Card>
  )
}
