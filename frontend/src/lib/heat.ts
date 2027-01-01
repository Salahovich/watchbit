import type { Heats } from '../backend/types'
import { t } from './lang'
import type { Level } from './load'

/** From where on it is warm, and too hot for long. These are degrees Celsius. */
export const LIMITS: Record<keyof Heats, [warm: number, hot: number]> = { cpu: [80, 95], gpu: [80, 90], disk: [60, 72] }

export function heatLevel(part: keyof Heats, degrees: number): Level {
  const [warm, hot] = LIMITS[part]
  return degrees <= 0 ? 'none' : degrees >= hot ? 'high' : degrees >= warm ? 'mid' : 'low'
}

export function heatText(part: keyof Heats, degrees: number): string {
  const [warm, hot] = LIMITS[part]
  switch (heatLevel(part, degrees)) {
    case 'none': return t('This one does not tell.')
    case 'low': return t('Normal. It is warm from {0} on.', `${warm} °C`)
    case 'mid': return t('Warm, as under a lot of work. It is too hot from {0} on.', `${hot} °C`)
    default: return t('Too hot. It becomes slower to protect itself. Look for dust and blocked air.')
  }
}

/** How good an internet delay is for games and calls. */
export function delayText(ms: number): string {
  if (ms < 0) return t('The internet does not answer.')
  if (ms === 0) return t('Not measured yet.')
  return ms < 30 ? t('Very quick, also for fast games.') : ms < 80 ? t('Good for games and calls.') : ms < 150 ? t('Fine for calls, but slow for fast games.') : t('Slow. Calls and games stutter.')
}
