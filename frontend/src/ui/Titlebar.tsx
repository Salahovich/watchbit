import { Window } from '@wailsio/runtime'
import { PanelLeft } from 'lucide-react'
import { createContext, type ReactNode, useContext } from 'react'
import { drawsWindowButtons, inDesktop } from '../lib/desktop'
import { WindowButtons } from './WindowButtons'
import { t } from '../lib/lang'

/** Whether only the icons of the sidebar are shown, and how to change that. */
export const SidebarControl = createContext({ narrow: false, toggle: (): void => {} })

/** The top of every page: its name, its own controls, and the window buttons. */
export function Titlebar({ title, children }: { title: string; children?: ReactNode }) {
  const { narrow, toggle } = useContext(SidebarControl)
  return (
    <header
      className="titlebar"
      data-window-buttons={drawsWindowButtons || undefined}
      onDoubleClick={(event) => {
        if (inDesktop && event.target === event.currentTarget) void Window.ToggleMaximise()
      }}
    >
      <button
        className="icon-button"
        aria-label={t('Sidebar')}
        aria-expanded={!narrow}
        title={narrow ? t('Expand the sidebar (Ctrl+B)') : t('Collapse the sidebar (Ctrl+B)')}
        onClick={toggle}
      >
        <PanelLeft size={16} />
      </button>
      <h1>{title}</h1>
      <div className="titlebar-actions">{children}</div>
      {drawsWindowButtons && <WindowButtons />}
    </header>
  )
}
