import { isolate, locale, many, t } from './lang'

const UNITS = ['', 'KB', 'MB', 'GB', 'TB']

/** Counts in steps of 1024, so sizes match Windows Explorer. */
export function formatBytes(bytes: number): string {
  let value = Math.max(0, bytes)
  let unit = 0
  while (value >= 1000 && unit < UNITS.length - 1) {
    value /= 1024
    unit++
  }
  if (unit === 0) return many(Math.round(value), '{0} byte', '{0} bytes')
  return isolate(`${value < 10 ? value.toFixed(2) : value < 100 ? value.toFixed(1) : Math.round(value)} ${UNITS[unit]}`)
}

/** For the top of a chart: 20 instead of 20.0. */
export const roundText = (text: string): string => text.replace(/\.0+(?=\s)/, '')

/** Rates change all the time, so they have fewer digits than sizes. */
export function formatRate(bytes: number): string {
  const kilos = bytes / 1024
  if (kilos < 1000) return isolate(`${Math.round(kilos)} KB/s`)
  return isolate(kilos < 1000 * 1024 ? `${(kilos / 1024).toFixed(1)} MB/s` : `${(kilos / 1024 ** 2).toFixed(1)} GB/s`)
}

/** What is not known is a dash. */
export const formatHeat = (degrees: number): string => (degrees > 0 ? isolate(`${Math.round(degrees)} °C`) : '–')

/** How long an answer took. Less than a millisecond is as good as nothing. */
export const formatDelay = (ms: number): string => (ms < 0 ? t('No answer') : ms === 0 ? '–' : ms < 1 ? isolate('< 1 ms') : isolate(`${Math.round(ms)} ms`))

/** One digit behind the point only where it matters. */
export function formatPercent(value: number): string {
  if (value < 0.05) return isolate('0%')
  return isolate(`${value < 9.95 ? value.toFixed(1) : Math.round(value)}%`)
}

const startOfDay = (time: number): number => new Date(time).setHours(0, 0, 0, 0)

export function formatWhen(time: number, now = Date.now()): string {
  const clock = formatTime(time)
  const days = Math.round((startOfDay(now) - startOfDay(time)) / 86_400_000)
  if (days === 0) return clock
  if (days === 1) return t('Yesterday, {0}', clock)
  return formatDay(time, now)
}

export function formatDay(time: number, now = Date.now()): string {
  const then = new Date(time)
  const sameYear = then.getFullYear() === new Date(now).getFullYear()
  return isolate(then.toLocaleDateString(locale, { day: 'numeric', month: 'short', year: sameYear ? undefined : 'numeric' }))
}

export const formatTime = (time: number, seconds = false): string =>
  isolate(new Date(time).toLocaleTimeString(locale, { hour: 'numeric', minute: '2-digit', second: seconds ? '2-digit' : undefined }))

/** How long something took, such as 40 seconds or 2 h 5 min. */
export function formatLong(seconds: number): string {
  if (seconds < 60) return t('{0} s', Math.round(seconds))
  const minutes = Math.round(seconds / 60)
  if (minutes < 60) return t('{0} min', minutes)
  return minutes % 60 ? t('{0} h {1} min', Math.floor(minutes / 60), minutes % 60) : t('{0} h', minutes / 60)
}

/** Connections are sold in bits. */
export const formatLink = (bytes: number): string => {
  const megabits = (bytes * 8) / 1e6
  return megabits >= 1000 ? isolate(`${Number((megabits / 1000).toFixed(1))} Gbit/s`) : isolate(`${Math.round(megabits)} Mbit/s`)
}
