import { Call, Events } from '@wailsio/runtime'
import { NeedsPermission } from './permission'
import type { AppState, Backend, Live, UpdateStatus } from './types'

const SERVICE = 'github.com/Salahovich/watchbit/internal/app.Service'

const call = async <Result = void>(method: string, ...values: unknown[]): Promise<Result> => {
  try {
    return await Call.ByName(`${SERVICE}.${method}`, ...values)
  } catch (reason) {
    const { message, cause } = reason as Error & { cause?: { administrator?: boolean } }
    throw cause?.administrator ? new NeedsPermission(message) : new Error(message)
  }
}

/** Talks to the Go engine in internal/app. */
export const engine: Backend = {
  state: () => call('State'),
  onState: (listener) => Events.On('state', ({ data }: { data: AppState }) => listener(data)),
  onLive: (listener) => Events.On('live', ({ data }: { data: Live }) => listener(data)),
  details: (app) => call('Details', app),
  icon: (app) => call('Icon', app),
  end: (app, admin) => call('End', app, admin),
  endProcess: (app, pid, admin) => call('EndProcess', app, pid, admin),
  closeWindows: (app, admin) => call('CloseWindows', app, admin),
  calm: (app, on, admin) => call('Calm', app, on, admin),
  show: (app) => call('Show', app),
  timeline: (from, to, points) => call('Timeline', from, to, points),
  moment: (from, to) => call('Moment', from, to),
  timelineSize: () => call('TimelineSize'),
  forgetTimeline: () => call('ForgetTimeline'),
  network: (span) => call('Network', span),
  networkApps: (span) => call('NetworkApps', span),
  startup: () => call('Startup'),
  switchStartup: (entry, on, admin) => call('SwitchStartup', entry, on, admin),
  startupChoices: () => call('StartupChoices'),
  addStartup: (key, name) => call('AddStartup', key, name),
  pickStartup: () => call('PickStartup'),
  removeStartup: (entry) => call('RemoveStartup', entry),
  startWithWindows: (on) => call('StartWithWindows', on),
  saveSettings: (settings) => call('SaveSettings', settings),
  dismissAlert: (id) => call('DismissAlert', id),
  advanced: () => call('Advanced'),
  games: () => call('Games'),
  startSensors: () => call('StartSensors'),
  open: (place) => call('Open', place),
  update: () => call('Update'),
  onUpdate: (listener) => Events.On('update', ({ data }: { data: UpdateStatus }) => listener(data)),
  checkUpdate: () => call('CheckUpdate'),
  restartToUpdate: () => call('RestartToUpdate'),
}
