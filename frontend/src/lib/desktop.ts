import { System } from '@wailsio/runtime'

interface WebViewWindow extends Window {
  chrome?: { webview?: unknown }
  webkit?: { messageHandlers?: unknown }
}

const host = window as WebViewWindow

/** False when the page is open in an ordinary browser during development. */
export const inDesktop = Boolean(host.chrome?.webview ?? host.webkit?.messageHandlers)

/** Windows and Linux have no title bar of their own here, so the page draws the buttons. */
export const drawsWindowButtons = inDesktop && !System.IsMac()
