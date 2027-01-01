import type { App, AppState } from '../backend/types'
import { formatBytes, formatPercent, formatRate } from './format'
import { t } from './lang'
import { lately, SQUEEZED } from './live'
import type { Metric } from './page'

export interface Verdict {
  mood: 'calm' | 'busy' | 'full'
  title: string
  detail: string
  /** Who has caused it, to go there. */
  app?: App
  metric: Metric
}

const most = (apps: App[], metric: Metric): App | undefined =>
  apps.reduce<App | undefined>((best, app) => (app.id !== SQUEEZED && (!best || app[metric] > best[metric]) ? app : best), undefined)

/** One sentence about how the computer is, and who has caused it. The worst thing comes first. */
export function verdictOf({ live, points }: Pick<AppState, 'live' | 'points'>): Verdict {
  const of = (metric: Metric): App | undefined => most(live.apps, metric)
  const memory = live.memoryAll ? (100 * live.now.memory) / live.memoryAll : 0
  if (memory >= 90) {
    const app = of('memory')
    return {
      mood: 'full', metric: 'memory', app, title: t('Memory is almost full'),
      detail: app ? t('Most of it belongs to {0}, {1}. Windows now moves parts to the disk, which is slow.', app.name, formatBytes(app.memory)) : '',
    }
  }
  const cpu = lately(points, (point) => point.cpu)
  if (cpu >= 75) {
    const app = of('cpu')
    // Only one that does a good part of the work is to blame.
    const blamed = app && app.cpu >= cpu * 0.35
    return {
      mood: 'busy', metric: 'cpu', app, title: blamed ? t('The processor is busy with {0}', app.name) : t('The processor is busy with many apps'),
      detail: app ? t('{0} of {1} in use come from {2}.', formatPercent(app.cpu), formatPercent(cpu), app.name) : '',
    }
  }
  const disk = lately(points, (point) => point.disk)
  if (disk >= 85) {
    const app = of('disk')
    return {
      mood: 'busy', metric: 'disk', app, title: t('The disk is busy'),
      detail: app ? t('Apps have to wait for their files. Most is read and written by {0}, {1}.', app.name, formatRate(app.disk)) : '',
    }
  }
  const gpu = lately(points, (point) => point.gpu)
  if (gpu >= 90) {
    const app = of('gpu')
    return {
      mood: 'busy', metric: 'gpu', app, title: app ? t('The graphics card is busy with {0}', app.name) : t('The graphics card is busy'),
      detail: t('That is normal for games and for work with pictures.'),
    }
  }
  const app = of('cpu')
  return {
    mood: 'calm', metric: 'cpu', app, title: t('All calm'),
    detail: app && app.cpu >= 0.5 ? t('Nothing slows this computer down. Most work comes from {0}, with {1} of the processor.', app.name, formatPercent(app.cpu)) : t('Nothing slows this computer down.'),
  }
}
