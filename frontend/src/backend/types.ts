export type Theme = 'system' | 'light' | 'dark'
export type Palette = 'watchbit' | 'nebula' | 'aurora' | 'neptune' | 'pulsar'

/** System is the language of Windows. */
export type Language = 'system' | 'en' | 'ar'

export interface Settings {
  language: Language
  theme: Theme
  palette: Palette
  /** Shows parts of the whole instead of sizes and rates. */
  percent: boolean
  keepDays: number
  stayOpen: boolean
  notify: boolean
  autoUpdate: boolean
  /** Measures the delay of the internet while the window is open. */
  ping: boolean
  /** 0 is a plan without a limit. */
  planGB: number
  renewalDay: number
  calm: string[]
  added: string[]
  told: string[]
}

/** The whole computer at one moment. Rates are bytes a second, the others are percent or bytes. */
export interface Point {
  at: number
  cpu: number
  memory: number
  gpu: number
  disk: number
  read: number
  wrote: number
  down: number
  up: number
}

export interface Disk {
  name: string
  letters: string
  busy: number
  read: number
  wrote: number
}

export type AppKind = 'app' | 'background' | 'windows'

/** What something uses right now. */
export interface Load {
  cpu: number
  memory: number
  gpu: number
  gpuMemory: number
  /** Read and wrote together. */
  disk: number
  read: number
  wrote: number
  /** Down and up together. */
  network: number
  down: number
  up: number
}

export interface App extends Load {
  id: string
  name: string
  kind: AppKind
  processes: number
  /** In efficiency mode. */
  calm: boolean
  /** Watchbit does not end it. */
  stays: boolean
}

export interface Live {
  now: Point
  memoryAll: number
  gpuMemory: number
  /** What the network card can receive, in bytes a second. */
  link: number
  disks: Disk[]
  apps: App[]
  processes: number
  /** In degrees Celsius, or 0 when they are not known. */
  heats: Heats
  /** What is left on the drive with Windows, and its letter. */
  free: number
  system: string
  /** The app that plays now, or empty. */
  game: string
  /** How long the internet and the router take to answer, in milliseconds. 0 is not known, and below 0 is no answer. */
  ping: number
  router: number
}

export interface Heats {
  cpu: number
  gpu: number
  disk: number
}

export interface Machine {
  processor: string
  cores: number
  graphics: string
  graphicsMemory: number
}

export interface Alert {
  id: string
  kind: 'plan' | 'leak' | 'disk' | 'room' | 'heat'
  title: string
  detail: string
  app: string
}

export interface AppState {
  live: Live
  points: Point[]
  machine: Machine
  settings: Settings
  alerts: Alert[]
  starts: boolean
  /** The app that Watchbit itself is. */
  self: string
  version: string
}

export interface Process {
  pid: number
  name: string
  cpu: number
  memory: number
  gpu: number
  gpuMemory: number
  read: number
  wrote: number
  since: number
}

export interface Details {
  path: string
  maker: string
  known: string
  windows: number
  processes: Process[]
}

/** A place in the timeline. Its times are in seconds. */
export interface Past {
  at: number
  /** False when Watchbit did not run. */
  known: boolean
  cpu: number
  peak: number
  memory: number
  gpu: number
  disk: number
  down: number
  up: number
  /** In degrees Celsius, or 0 when they are not known. */
  cpuHeat: number
  gpuHeat: number
}

export interface Usage {
  id: string
  name: string
  cpu: number
  memory: number
  gpu: number
  disk: number
}

export interface Spike {
  from: number
  to: number
  kind: 'cpu' | 'disk' | 'memory'
  level: number
  app: Usage
}

export interface View {
  from: number
  to: number
  step: number
  points: Past[]
  spikes: Spike[]
}

export type Span = 'day' | 'week' | 'month' | 'plan'

export interface Amount {
  at: number
  down: number
  up: number
}

export interface AppTraffic {
  id: string
  name: string
  down: number
  up: number
}

export interface Plan {
  from: number
  to: number
  limit: number
  used: number
  end: number
  /** When nothing is left, or 0. */
  empty: number
}

export interface Network {
  offline: boolean
  hours: boolean
  steps: Amount[]
  plan: Plan
}

export interface StartupEntry {
  id: string
  name: string
  title: string
  maker: string
  path: string
  app: string
  on: boolean
  everyone: boolean
  missing: boolean
  /** Watchbit has made it, so it can be removed here. */
  added: boolean
}

/** An app that does not start with Windows yet. */
export interface StartupChoice {
  key: string
  name: string
  app: string
}

/** What does not change every second. What is not known is 0 or empty. */
export interface Advanced {
  memory: { kind: string; count: number; slots: number; speed: number; rated: number }
  screens: { width: number; height: number; rate: number; best: number }[]
  driver: { version: string; date: number }
  /** When Windows has started. */
  started: number
  battery: { there: boolean; level: number; charging: boolean; health: number; cycles: number }
  disks: DiskHealth[]
  volumes: { letter: string; name: string; free: number; size: number; system: boolean }[]
  sensors: {
    /** Whether the heat of the processor can be read. It may need a driver first. */
    heat: 'on' | 'off' | 'driver' | 'none'
    /** Whether somebody can count the pictures of a game. */
    frames: boolean
    problem: string
  }
}

export interface DiskHealth {
  name: string
  letters: string
  spins: boolean
  heat: number
  /** How much of its life is used, in percent, when it tells. */
  worn: number
  tells: boolean
  failing: boolean
}

/** A time when one app kept the graphics card busy. Its times are in seconds. */
export interface Game {
  id: string
  name: string
  from: number
  to: number
  gpu: number
  peak: number
  memory: number
  gpuHeat: number
  cpuHeat: number
  fps: number
}

/** What Watchbit can open outside of itself. */
export type Place = 'display' | 'storage' | 'updates' | 'driver'

/** State of the signed-feed updater. */
export interface UpdateStatus {
  current: string
  possible: boolean
  looking: boolean
  checked?: number
  version?: string
  notes: string[]
  size: number
  received: number
  ready: boolean
  problem?: string
}

/** With admin, Windows asks the person first. Without it, these fail with NeedsPermission when Windows wants that. */
export interface Backend {
  state(): Promise<AppState>
  onState(listener: (state: AppState) => void): () => void
  onLive(listener: (live: Live) => void): () => void
  details(app: string): Promise<Details>
  icon(app: string): Promise<string>
  end(app: string, admin: boolean): Promise<void>
  endProcess(app: string, pid: number, admin: boolean): Promise<void>
  closeWindows(app: string, admin: boolean): Promise<void>
  calm(app: string, on: boolean, admin: boolean): Promise<void>
  show(app: string): Promise<void>
  timeline(from: number, to: number, points: number): Promise<View>
  moment(from: number, to: number): Promise<Usage[]>
  timelineSize(): Promise<{ bytes: number; since: number }>
  forgetTimeline(): Promise<void>
  network(span: Span): Promise<Network>
  networkApps(span: Span): Promise<AppTraffic[]>
  startup(): Promise<StartupEntry[]>
  switchStartup(entry: string, on: boolean, admin: boolean): Promise<void>
  startupChoices(): Promise<StartupChoice[]>
  addStartup(key: string, name: string): Promise<void>
  /** Opens the dialog of Windows for files. Resolves to false when nothing was chosen. */
  pickStartup(): Promise<boolean>
  removeStartup(entry: string): Promise<void>
  startWithWindows(on: boolean): Promise<void>
  saveSettings(settings: Settings): Promise<void>
  dismissAlert(id: string): Promise<void>
  advanced(): Promise<Advanced>
  games(): Promise<Game[]>
  /** Always makes Windows ask. */
  startSensors(): Promise<void>
  open(place: Place): Promise<void>
  update(): Promise<UpdateStatus>
  onUpdate(listener: (status: UpdateStatus) => void): () => void
  checkUpdate(): Promise<void>
  restartToUpdate(): Promise<void>
}
