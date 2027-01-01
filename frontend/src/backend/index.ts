import { inDesktop } from '../lib/desktop'
import { engine } from './engine'
import { sample } from './sample'
import type { Backend } from './types'

/** The engine in the desktop app, and a made-up computer in a browser. */
export const backend: Backend = inDesktop ? engine : sample()
