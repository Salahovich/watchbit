import { useCallback, useMemo, useState } from 'react'
import { AdvancedPage } from '../advanced/AdvancedPage'
import { AppsPage } from '../apps/AppsPage'
import { backend } from '../backend'
import { justChosen } from '../lib/lang'
import type { Metric, Page, Sort } from '../lib/page'
import { NetworkPage } from '../network/NetworkPage'
import { OverviewPage } from '../overview/OverviewPage'
import { type Section, SettingsPage } from '../settings/SettingsPage'
import { StartupPage } from '../startup/StartupPage'
import { TimelinePage } from '../timeline/TimelinePage'
import { SidebarControl } from '../ui/Titlebar'
import { Permission } from '../ui/Permission'
import { run } from '../ui/run'
import { Toast } from '../ui/Toast'
import { Units } from '../ui/Units'
import { useLanguage } from '../ui/useLanguage'
import { useTheme } from '../ui/useTheme'
import { Sidebar } from './Sidebar'
import { useAppState } from './useAppState'
import { useSidebar } from './useSidebar'

export function App() {
  const state = useAppState()
  const [page, setPage] = useState<Page>(justChosen ? 'settings' : 'overview')
  const [section, setSection] = useState<Section>('appearance')
  const [sort, setSort] = useState<Sort>({ by: 'cpu', up: false })
  const [open, setOpen] = useState<string>()
  const sidebar = useSidebar()
  useTheme(state?.settings)
  useLanguage(state?.settings.language)
  const showApps = useCallback((metric: Metric, app?: string) => {
    setSort({ by: metric, up: false })
    setOpen(app)
    setPage('apps')
  }, [])

  const settings = state?.settings
  const units = useMemo(
    () => ({ percent: settings?.percent ?? false, choose: (percent: boolean) => void (settings && run(() => backend.saveSettings({ ...settings, percent }))) }),
    [settings],
  )

  if (!state) return null
  return (
    <SidebarControl value={sidebar}>
      <Units value={units}>
        <div className="app" data-narrow={sidebar.narrow || undefined}>
          <Sidebar state={state} page={page} onPage={setPage} />
          <main className="main">
            {page === 'overview' && <OverviewPage state={state} onPage={setPage} onApps={showApps} />}
            {page === 'apps' && <AppsPage state={state} sort={sort} onSort={setSort} open={open} onOpen={setOpen} />}
            {page === 'timeline' && <TimelinePage state={state} />}
            {page === 'network' && (
              <NetworkPage
                settings={state.settings}
                onSettings={() => {
                  setSection('plan')
                  setPage('settings')
                }}
              />
            )}
            {page === 'startup' && <StartupPage apps={state.live.apps} />}
            {page === 'advanced' && <AdvancedPage state={state} />}
            {page === 'settings' && <SettingsPage state={state} section={section} onSection={setSection} />}
          </main>
          <Permission />
          <Toast />
        </div>
      </Units>
    </SidebarControl>
  )
}
