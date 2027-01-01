import { inDesktop } from '../lib/desktop'
import { engine } from './engine'
import { sample } from './sample'
import type { Backend } from './types'
import { inWords } from './words'

/** The engine in the desktop app, and a made-up computer in a browser. */
export const backend: Backend = inWords(inDesktop ? engine : sample())
