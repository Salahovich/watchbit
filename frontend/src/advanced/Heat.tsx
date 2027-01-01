import { Cpu, Gpu, HardDrive, Thermometer } from 'lucide-react'
import { useState } from 'react'
import { backend } from '../backend'
import type { Advanced, Heats, Live, Machine } from '../backend/types'
import { formatHeat } from '../lib/format'
import { heatLevel, heatText } from '../lib/heat'
import { t } from '../lib/lang'
import { askPermission } from '../ui/Permission'
import { run } from '../ui/run'
import { Card, Fact } from './Card'
import { DriverDialog } from './DriverDialog'

interface Props {
  live: Live
  machine: Machine
  advanced: Advanced
  again: () => void
}

/** Lets Windows ask, and then reads what only an administrator can. */
export async function startSensors(why: string, again: () => void): Promise<void> {
  if (!(await askPermission(why))) return
  await run(() => backend.startSensors())
  again()
}

/** How hot everything is, and whether that is normal. */
export function Heat({ live: { heats }, machine, advanced: { disks, sensors }, again }: Props) {
  const [driver, setDriver] = useState(false)
  const show = (): void => {
    if (sensors.heat === 'driver') setDriver(true)
    else void startSensors(t('Only an administrator can read how hot the processor is. It works until you quit Watchbit.'), again)
  }
  const hottest = disks.reduce<(typeof disks)[number] | undefined>((best, disk) => (!best || disk.heat > best.heat ? disk : best), undefined)
  const diskHeat = heats.disk || (hottest?.heat ?? 0)
  const hidden = heats.cpu <= 0 && (sensors.heat === 'off' || sensors.heat === 'driver')
  return (
    <Card icon={Thermometer} title={t('Temperature')}>
      <Fact
        icon={Cpu} name={t('Processor')} note={heats.cpu > 0 ? about('cpu', heats.cpu, machine.processor) : waiting(sensors)}
        level={heatLevel('cpu', heats.cpu)} part={hidden ? undefined : heats.cpu / 100}
        value={hidden ? <button className="button" onClick={show}>{t('Show')}</button> : formatHeat(heats.cpu)}
      />
      {machine.graphics && (
        <Fact icon={Gpu} name={t('Graphics card')} note={about('gpu', heats.gpu, machine.graphics)} value={formatHeat(heats.gpu)} level={heatLevel('gpu', heats.gpu)} part={heats.gpu / 100} />
      )}
      {hottest && (
        <Fact
          icon={HardDrive} name={disks.length > 1 ? t('Hottest disk') : t('Disk')} note={about('disk', diskHeat, hottest.name)}
          value={formatHeat(diskHeat)} level={heatLevel('disk', diskHeat)} part={diskHeat / 100}
        />
      )}
      {driver && <DriverDialog onClose={() => setDriver(false)} />}
    </Card>
  )
}

/** The model is enough while all is normal. */
const about = (part: keyof Heats, degrees: number, model: string): string => (heatLevel(part, degrees) === 'low' ? model : heatText(part, degrees))

/** Why the processor has no number. */
function waiting({ heat, problem }: Advanced['sensors']): string {
  switch (heat) {
    case 'on': return problem ? t('It cannot be read: {0}', problem) : t('Not measured yet.')
    case 'none': return t('Watchbit does not know the sensor of this processor.')
    case 'driver': return t('Windows only shows it with a small driver.')
    default: return t('Windows only shows it to an administrator.')
  }
}
