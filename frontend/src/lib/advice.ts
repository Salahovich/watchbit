import type { Advanced, Place } from '../backend/types'
import { formatBytes, formatLong } from './format'
import { locale, t } from './lang'

export interface Advice {
  id: string
  /** Something may break or get lost, and not only be slower. */
  serious?: boolean
  title: string
  detail: string
  /** Where one can change it, and what the button says. */
  place?: { to: Place; name: string }
}

const DAY = 86_400_000
const GB = 1024 ** 3

/** What a person could do to have a better computer. It only says what is worth the effort. */
export function adviceOf({ memory, screens, driver, started, battery, disks, volumes }: Advanced, now = Date.now()): Advice[] {
  const list: Advice[] = []
  for (const { name, letters, failing, tells, worn } of disks) {
    if (failing) list.push({ id: `failing ${name}`, serious: true, title: t('{0} is failing', name), detail: t('The disk itself says so. Copy what you need from {0} to another one now.', letters) })
    else if (tells && worn >= 90) list.push({ id: `worn ${name}`, serious: true, title: t('{0} has used {1} of its life', name, `${worn}%`), detail: t('It still works, but have a backup, and think about a new one.') })
  }
  for (const { letter, free, size } of volumes) {
    if (size > 40 * GB && free < 30 * GB && free / size < 0.1)
      list.push({ id: `room ${letter}`, title: t('{0} is getting full', letter), detail: t('{0} of {1} are free.', formatBytes(free), formatBytes(size)), place: { to: 'storage', name: t('Free some space') } })
  }
  if (memory.speed > 0 && memory.speed < memory.rated * 0.95)
    list.push({ id: 'memory', title: t('Your memory could be faster'), detail: t('It runs at {0}, but can do {1}. Switch on XMP or EXPO in the settings of the mainboard (BIOS).', `${memory.speed} MT/s`, `${memory.rated} MT/s`) })
  screens.forEach(({ rate, best }, i) => {
    if (rate > 1 && best > rate * 1.1)
      list.push({
        id: `screen ${i}`, title: screens.length > 1 ? t('Screen {0} could be smoother', i + 1) : t('Your screen could be smoother'),
        detail: t('It shows {0} pictures a second, but can show {1}.', rate, best), place: { to: 'display', name: t('Change it') },
      })
  })
  if (driver.date > 0 && now - driver.date > 365 * DAY)
    list.push({ id: 'driver', title: t('The graphics driver is old'), detail: t('It is from {0}. A newer one from the maker of the card often makes games run better.', new Date(driver.date).toLocaleDateString(locale, { month: 'long', year: 'numeric' })) })
  if (battery.there && battery.health > 0 && battery.health < 60)
    list.push({ id: 'battery', title: t('The battery is worn'), detail: t('It only holds {0} of what it did when it was new.', `${Math.round(battery.health)}%`) })
  if (now - started > 14 * DAY)
    list.push({ id: 'restart', title: t('Windows has not restarted for {0}', formatRunning(now - started)), detail: t('A restart finishes updates, and often cures small problems.') })
  return list
}

/** How long something runs already, such as 5 days or 3 h 10 min. */
export const formatRunning = (ms: number): string => (ms >= 2 * DAY ? t('{0} days', Math.floor(ms / DAY)) : formatLong(ms / 1000))
