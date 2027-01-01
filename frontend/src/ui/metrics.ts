import { ArrowDown, ArrowUp, Cpu, Gpu, HardDrive, type LucideIcon, MemoryStick, Microchip, Network } from 'lucide-react'
import type { Load } from '../backend/types'
import { t } from '../lib/lang'
import type { Metric } from '../lib/page'

interface Look {
  name: string
  icon: LucideIcon
  /** What is not clear from the name. */
  note?: string
}

export const METRICS: Record<Metric, Look> = {
  cpu: { name: t('Processor'), icon: Cpu, note: t('Counts the speed of the processor too, like the Task Manager.') },
  memory: { name: t('Memory'), icon: MemoryStick },
  gpu: { name: t('GPU'), icon: Gpu, note: t('The graphics card') },
  gpuMemory: { name: t('VRAM'), icon: Microchip, note: t('Memory on the graphics card') },
  disk: { name: t('Disk'), icon: HardDrive, note: t('What apps read and write, also when it comes from memory. The disk itself often does less.') },
  network: { name: t('Network'), icon: Network, note: t('The average of the last seconds') },
}

export const METRIC_KEYS = Object.keys(METRICS) as Metric[]

/** Two directions that are shown together. */
export const PAIRS: Partial<Record<Metric, { key: keyof Load; name: string; icon: LucideIcon }[]>> = {
  disk: [{ key: 'read', name: t('Read'), icon: ArrowDown }, { key: 'wrote', name: t('Written'), icon: ArrowUp }],
  network: [{ key: 'down', name: t('Download'), icon: ArrowDown }, { key: 'up', name: t('Upload'), icon: ArrowUp }],
}
