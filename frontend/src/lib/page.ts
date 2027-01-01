/** The pages of the app. */
export type Page = 'overview' | 'apps' | 'timeline' | 'network' | 'startup' | 'advanced' | 'settings'

/** What an app can use. */
export type Metric = 'cpu' | 'memory' | 'gpu' | 'gpuMemory' | 'disk' | 'network'

/** The order of the list of apps. */
export interface Sort {
  by: Metric | 'name'
  /** The smallest first, or A to Z. */
  up: boolean
}

/** What the timeline has written down for each app. */
export type PastMetric = Exclude<Metric, 'gpuMemory' | 'network'>
