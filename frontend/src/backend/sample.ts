import { keptLanguage } from '../lib/lang'
import { NeedsPermission } from './permission'
import type { App, AppKind, AppState, Backend, Live, Past, Settings, Spike, Usage } from './types'

const GB = 1024 ** 3
const MB = 1024 ** 2
const memoryAll = 16 * GB

type Made = [id: string, name: string, kind: AppKind, processes: number, cpu: number, memory: number, gpu: number, disk: number]

const MADE: Made[] = [
  ['c:\\apps\\browser.exe', 'Harbor Browser', 'app', 23, 6, 2.6 * GB, 9, 900_000],
  ['c:\\apps\\code.exe', 'Code Studio', 'app', 14, 4, 1.7 * GB, 2, 400_000],
  ['c:\\apps\\chat.exe', 'Chatter', 'app', 6, 1.2, 640 * MB, 1, 30_000],
  ['c:\\apps\\music.exe', 'Tunes', 'app', 5, 0.6, 310 * MB, 0.4, 20_000],
  ['c:\\apps\\watchbit.exe', 'Watchbit', 'app', 7, 0.4, 120 * MB, 0.6, 8000],
  ['c:\\apps\\sync.exe', 'Cloud Sync', 'background', 2, 0.9, 210 * MB, 0, 2_400_000],
  ['c:\\apps\\node.exe', 'Node.js', 'background', 4, 2.4, 780 * MB, 0, 120_000],
  ['msmpeng.exe', 'Microsoft Defender', 'windows', 1, 1.8, 240 * MB, 0, 1_600_000],
  ['c:\\windows\\svchost.exe', 'Windows services', 'windows', 78, 0.8, 900 * MB, 0, 60_000],
  ['c:\\windows\\dwm.exe', 'Window manager', 'windows', 1, 0.7, 130 * MB, 4, 0],
  ['c:\\windows\\explorer.exe', 'Windows Explorer', 'windows', 1, 0.3, 190 * MB, 0.2, 4000],
  ['system', 'Windows kernel', 'windows', 1, 0.6, 3 * MB, 0, 300_000],
]

const settings: Settings = { language: keptLanguage(), theme: 'system', palette: 'watchbit', percent: false, keepDays: 30, stayOpen: true, notify: true, autoUpdate: true, ping: true, planGB: 250, renewalDay: 5, calm: [], added: [], told: [] }
const wave = (at: number, speed: number, shift = 0): number => 0.5 + 0.5 * Math.sin(at / speed + shift) * Math.cos(at / (speed * 2.7) + shift * 3)

const flows = (disk: number, network: number) => ({ disk, read: disk * 0.7, wrote: disk * 0.3, network, down: network * 0.9, up: network * 0.1 })

/** A made-up computer, to work on the interface in a browser. Add ?busy to the address for a hard day. */
export function sample(): Backend {
  const busy = location.search.includes('busy')
  const listeners = new Set<(state: AppState) => void>()
  let kept = settings
  let starts = false
  let gone: string[] = []
  const calm = new Set<string>()
  let entries = [
    { id: 'user.a', name: 'Chatter', title: 'Chatter', maker: 'Chatter Inc.', path: 'C:\\Apps\\chat.exe', app: 'c:\\apps\\chat.exe', on: true, everyone: false, missing: false, added: false },
    { id: 'all.b', name: 'Sync', title: 'Cloud Sync', maker: 'Cloud Company', path: 'C:\\Apps\\sync.exe', app: 'c:\\apps\\sync.exe', on: true, everyone: true, missing: false, added: false },
    { id: 'user.c', name: 'Old', title: 'Old Updater', maker: '', path: 'C:\\Old\\update.exe', app: 'c:\\old\\update.exe', on: false, everyone: false, missing: true, added: false },
  ]

  const look = (at: number): Live => {
    const apps: App[] = MADE.filter(([id]) => !gone.includes(id)).map(([id, name, kind, processes, cpu, memory, gpu, disk], i) => {
      const w = wave(at / 1000, 5, i)
      const more = busy && i === 6 ? 24 : 1
      return { id, name, kind, processes, cpu: cpu * w * 1.8 * more, memory, gpu: gpu * w * 2, gpuMemory: gpu * 90 * MB, ...flows(disk * w * 2, i < 7 ? disk * w * 1.4 : 0), calm: calm.has(id), stays: kind === 'windows' || i === 4 }
    })
    const sum = (of: (app: App) => number): number => apps.reduce((all, app) => all + of(app), 0)
    const disk = sum((app) => app.disk)
    const now = {
      at, cpu: Math.min(100, sum((app) => app.cpu)), memory: sum((app) => app.memory) + 2.4 * GB, gpu: Math.min(100, sum((app) => app.gpu)),
      disk: Math.min(100, disk / 2e5), read: disk * 0.7, wrote: disk * 0.3, down: 3.4e6 * wave(at / 1000, 8) ** 2, up: 3e5 * wave(at / 1000, 6, 2),
    }
    const heats = { cpu: 0, gpu: 48 + now.gpu * 0.4, disk: busy ? 74 : 41 }
    return { heats, free: (busy ? 8 : 112) * GB, system: 'C:', game: busy ? 'c:\\apps\\browser.exe' : '', ping: 24 + 6 * wave(at / 1000, 9), router: 0.6, now, memoryAll, gpuMemory: 2.1 * GB, link: 125e6, apps, processes: 143, disks: [{ name: 'Fast SSD 1TB', letters: 'C: D:', busy: now.disk, read: now.read, wrote: now.wrote }] }
  }
  const state = (): AppState => {
    const now = Date.now()
    return {
      live: look(now), points: Array.from({ length: 60 }, (_, i) => look(now - (59 - i) * 1000).now), settings: kept, starts, version: __APP_VERSION__, self: 'c:\\apps\\watchbit.exe',
      machine: { processor: 'Intel Core i5-12400F', cores: 12, graphics: 'AMD Radeon RX 6650 XT', graphicsMemory: 8 * GB },
      alerts: busy ? [{ id: 'leak', kind: 'leak', app: MADE[6]![0], title: 'Node.js uses more and more memory', detail: 'From 0.8 to 3.1 GB in 3 hours, without going down. Starting it again usually helps.' }] : [],
    }
  }
  const tell = (): void => listeners.forEach((listener) => listener(state()))
  const usage = (i: number, cpu: number): Usage => ({ id: MADE[i]![0], name: MADE[i]![1], cpu, memory: MADE[i]![5], gpu: MADE[i]![6], disk: MADE[i]![7] })
  const spiky = (at: number): boolean => at % 5400 > 4500 && at % 5400 < 4900

  return {
    state: async () => state(),
    onState: (listener) => (listeners.add(listener), () => listeners.delete(listener)),
    onLive: (listener) => {
      const clock = setInterval(() => listener(look(Date.now())), 1000)
      return () => clearInterval(clock)
    },
    details: async (app) => {
      const [id, name, , processes, cpu, memory, gpu, disk] = MADE.find(([one]) => one === app) ?? MADE[0]!
      return {
        path: id.replace('c:\\apps', 'C:\\Program Files\\Apps'), maker: `${name} Company`, known: id.includes('svchost') ? 'Many services of Windows share this program, such as updates, sound and the network.' : '', windows: 1,
        processes: Array.from({ length: processes }, (_, i) => ({ pid: 1200 + i * 44, name: id.split('\\').at(-1)!, cpu: cpu / processes, memory: memory / (i + 1.6), gpu: gpu / processes, gpuMemory: (gpu * 90 * MB) / processes, read: (disk * 0.7) / processes, wrote: (disk * 0.3) / processes, since: Date.now() - 8e6 })),
      }
    },
    icon: async () => '',
    end: async (app) => {
      gone = [...gone, app]
    },
    endProcess: async (_app, _pid, admin) => {
      if (!admin) throw new NeedsPermission('This needs the permission of an administrator.')
    },
    closeWindows: async (app) => {
      gone = [...gone, app]
    },
    calm: async (app, on) => {
      if (on) calm.add(app)
      else calm.delete(app)
      tell()
    },
    show: async () => {
      throw new Error('There are no files in the browser.')
    },
    timeline: async (from, to, count) => {
      const step = Math.max(10, Math.ceil((to - from) / count / 10) * 10)
      const begin = from - (from % step)
      const points: Past[] = []
      const spikes: Spike[] = []
      for (let at = begin; at < to; at += step) {
        const high = spiky(at)
        const known = !(at % 86_400 > 7200 && at % 86_400 < 14_400)
        const cpu = high ? 88 + 8 * wave(at, 90) : 10 + 22 * wave(at, 700)
        // A break is only one point.
        if (!known && points.at(-1)?.known === false) continue
        points.push({
          at, known, cpu, peak: Math.min(100, cpu + 14 * wave(at, 50)), memory: (8 + 3 * wave(at, 9000)) * GB, gpu: 6 + 30 * wave(at, 2400, 1) ** 3, disk: high ? 60 : 8 * wave(at, 400, 2),
          down: 4e6 * wave(at, 1300) ** 4, up: 4e5 * wave(at, 900, 1) ** 3, cpuHeat: 0, gpuHeat: 46 + 30 * wave(at, 2400, 1) ** 3,
        })
        if (known && high && !spiky(at - step)) spikes.unshift({ from: at, to: at + 400, kind: spikes.length % 3 === 1 ? 'disk' : 'cpu', level: 93, app: usage(spikes.length % 3 === 1 ? 5 : 6, 61) })
      }
      return { from: begin, to, step, points, spikes: spikes.slice(0, 30) }
    },
    moment: async (from) => [usage(6, spiky(from) ? 61 : 3), usage(0, 8), usage(1, 5), usage(7, 2), usage(8, 1), usage(5, 0.8), usage(2, 0.6)],
    timelineSize: async () => ({ bytes: 21 * MB, since: Date.now() / 1000 - 12 * 86_400 }),
    forgetTimeline: async () => {},
    network: async (span) => {
      const hours = span === 'day'
      const count = hours ? 24 : { week: 7, month: 30, plan: 26, day: 0 }[span]
      const midnight = new Date().setHours(0, 0, 0, 0)
      const steps = Array.from({ length: count }, (_, i) => {
        const at = hours ? midnight + i * 3.6e6 : midnight - (count - 1 - i) * 8.64e7
        const size = at > Date.now() ? 0 : (hours ? 0.3 : 6.5) * GB * (0.25 + wave(i, 1.3))
        return { at, down: size, up: size * 0.13 }
      })
      const limit = kept.planGB * GB
      return { offline: false, hours, steps, plan: { from: midnight - 2.2e9, to: midnight + 4 * 8.64e7, limit, used: 171 * GB, end: 268 * GB, empty: limit && limit < 268 * GB ? midnight + 3 * 8.64e7 : 0 } }
    },
    networkApps: async () => MADE.map(([id, name], i) => ({ id, name, down: (70 * GB) / (i * i + 1), up: (8 * GB) / (i * i + 1) })),
    startup: async () => entries,
    switchStartup: async (id, on, admin) => {
      if (!admin && id.startsWith('all')) throw new NeedsPermission('This needs the permission of an administrator.')
      entries = entries.map((entry) => (entry.id === id ? { ...entry, on } : entry))
    },
    startupChoices: async () => MADE.slice(0, 6).filter(([id]) => !entries.some(({ app }) => app === id)).map(([id, name]) => ({ key: id, name, app: id })),
    addStartup: async (key, name) => {
      entries = [...entries, { id: `user.${name}`, name, title: name, maker: '', path: key, app: key, on: true, everyone: false, missing: false, added: true }]
    },
    pickStartup: async () => false,
    removeStartup: async (id) => {
      entries = entries.filter((entry) => entry.id !== id)
    },
    startWithWindows: async (on) => {
      starts = on
      tell()
    },
    saveSettings: async (next) => {
      kept = next
      tell()
    },
    dismissAlert: async () => {},
    advanced: async () => ({
      memory: { kind: 'DDR4', count: 2, slots: 4, speed: busy ? 2133 : 3600, rated: 3600 }, driver: { version: '32.0.1', date: Date.now() - (busy ? 500 : 20) * 8.64e7 }, started: Date.now() - (busy ? 19 : 1.2) * 8.64e7,
      screens: [{ width: 2560, height: 1440, rate: busy ? 60 : 144, best: 144 }, { width: 1920, height: 1080, rate: 75, best: 75 }], battery: { there: busy, level: 71, charging: false, health: 54, cycles: 620 },
      disks: [{ name: 'Fast SSD 1TB', letters: 'C: D:', spins: false, heat: 41, worn: 5, tells: true, failing: false }, { name: 'Old Disk 2TB', letters: 'E:', spins: true, heat: 0, worn: 0, tells: false, failing: busy }],
      volumes: [{ letter: 'C:', name: 'System', free: (busy ? 8 : 112) * GB, size: 240 * GB, system: true }, { letter: 'D:', name: 'Games', free: 310 * GB, size: 700 * GB, system: false }, { letter: 'E:', name: '', free: 900 * GB, size: 1860 * GB, system: false }],
      sensors: { heat: busy ? 'off' : 'driver', frames: !busy, problem: '' },
    }),
    games: async () => [
      { id: 'c:\\games\\football.exe', name: 'Football 27', from: Date.now() / 1000 - 9000, to: Date.now() / 1000 - 4200, gpu: 71, peak: 97, memory: 5.2 * GB, gpuHeat: 74, cpuHeat: 0, fps: 118 },
      { id: 'c:\\games\\island.exe', name: 'Lost Island', from: Date.now() / 1000 - 190_000, to: Date.now() / 1000 - 178_000, gpu: 88, peak: 99, memory: 8.9 * GB, gpuHeat: 81, cpuHeat: 77, fps: 0 },
    ],
    startSensors: async () => {
      throw new Error('There are no sensors in the browser.')
    },
    open: async () => {},
    update: async () => ({
      current: __APP_VERSION__,
      possible: false,
      looking: false,
      notes: [],
      size: 0,
      received: 0,
      ready: false,
    }),
    onUpdate: () => () => {},
    checkUpdate: async () => {},
    restartToUpdate: async () => {},
  }
}
