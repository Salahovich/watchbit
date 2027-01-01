import { ChartNoAxesColumn, History, Info, type LucideIcon, Palette, SlidersHorizontal } from 'lucide-react'
import { type ReactNode, useEffect, useRef } from 'react'
import { backend } from '../backend'
import type { AppState, Language, Settings, Theme } from '../backend/types'
import { formatBytes, formatPercent } from '../lib/format'
import { t } from '../lib/lang'
import { Logo } from '../ui/Logo'
import { run } from '../ui/run'
import { Segments, Setting, Switch } from '../ui/Setting'
import { Titlebar } from '../ui/Titlebar'
import { useSlidingMark } from '../ui/useSlidingMark'
import { PaletteChoice } from './PaletteChoice'
import { PlanSettings } from './PlanSettings'
import { TimelineSettings } from './TimelineSettings'

export type Section = 'appearance' | 'general' | 'timeline' | 'plan' | 'about'

const SECTIONS: Record<Section, { name: string; icon: LucideIcon }> = {
  appearance: { name: t('Appearance'), icon: Palette },
  general: { name: t('General'), icon: SlidersHorizontal },
  timeline: { name: t('Timeline'), icon: History },
  plan: { name: t('Internet plan'), icon: ChartNoAxesColumn },
  about: { name: t('About'), icon: Info },
}

const THEMES: Record<Theme, string> = { system: t('System'), light: t('Light'), dark: t('Dark') }
// Each one in its own language, so that people find theirs.
const LANGUAGES: Record<Language, string> = { system: t('System'), en: 'English', ar: 'العربية' }

export interface SectionProps {
  state: AppState
  save: (changes: Partial<Settings>) => void
}

/** Sections on the left, and the settings of one of them on the right. */
export function SettingsPage({ state, section, onSection }: { state: AppState; section: Section; onSection: (section: Section) => void }) {
  const nav = useRef<HTMLElement>(null)
  const scroll = useRef<HTMLDivElement>(null)
  useSlidingMark(nav, section)
  useEffect(() => {
    scroll.current?.scrollTo(0, 0)
  }, [section])
  const save = (changes: Partial<Settings>): void => void run(() => backend.saveSettings({ ...state.settings, ...changes }))
  const Content = CONTENT[section]
  return (
    <>
      <Titlebar title={t('Settings')} />
      <div ref={scroll} className="scroll">
        <div className="settings">
          <nav ref={nav} className="settings-nav" aria-label={t('Settings')} data-marks>
            {(Object.keys(SECTIONS) as Section[]).map((key) => {
              const { name, icon: Icon } = SECTIONS[key]
              return (
                <button key={key} className="view" aria-current={key === section || undefined} onClick={() => onSection(key)}>
                  <Icon size={16} aria-hidden />
                  <span>{name}</span>
                </button>
              )
            })}
          </nav>
          <div className="settings-content">
            <div key={section} className="settings-column">
              <h2>{SECTIONS[section].name}</h2>
              <Content state={state} save={save} />
            </div>
          </div>
        </div>
      </div>
    </>
  )
}

const CONTENT: Record<Section, (props: SectionProps) => ReactNode> = {
  appearance: ({ state: { settings }, save }) => (
    <>
      <PaletteChoice value={settings.palette} onChange={(palette) => save({ palette })} />
      <Setting title={t('Light or dark')} note={t('System does the same as Windows.')}>
        <Segments label={t('Light or dark')} options={THEMES} value={settings.theme} onChange={(theme) => save({ theme })} />
      </Setting>
      <Setting title={t('Language')} note={t('System is the language of Windows.')}>
        <Segments label={t('Language')} options={LANGUAGES} value={settings.language} onChange={(language) => save({ language })} />
      </Setting>
    </>
  ),
  general: ({ state: { settings, starts }, save }) => (
    <>
      <Setting title={t('Start with Windows')} note={t('Without a window, only beside the clock. Then the timeline has no gaps.')}>
        <Switch label={t('Start with Windows')} checked={starts} onChange={(on) => void run(() => backend.startWithWindows(on))} />
      </Setting>
      <Setting title={t('Stay when the window is closed')} note={t('The timeline goes on. To quit, use the icon beside the clock.')}>
        <Switch label={t('Stay when the window is closed')} checked={settings.stayOpen} onChange={(stayOpen) => save({ stayOpen })} />
      </Setting>
      <Setting title={t('Notifications')} note={t('When an app uses more and more memory, the internet plan runs out, or a disk, the room on it or the heat is a real problem.')}>
        <Switch label={t('Notifications')} checked={settings.notify} onChange={(notify) => save({ notify })} />
      </Setting>
      <Setting title={t('Measure the internet delay')} note={t('Sends an empty ping to your router and to 1.1.1.1, a server of Cloudflare, every 5 seconds, and only while the window is open.')}>
        <Switch label={t('Measure the internet delay')} checked={settings.ping} onChange={(ping) => save({ ping })} />
      </Setting>
    </>
  ),
  timeline: TimelineSettings,
  plan: PlanSettings,
  about: ({ state: { version, self, live } }) => {
    const own = live.apps.find(({ id }) => id === self)
    return (
      <>
        <div className="about">
          <Logo size={40} />
          <div>
            <h3>Watchbit {version}</h3>
            <p className="note">{t('What Watchbit sees stays on this computer.')}</p>
          </div>
        </div>
        {own && (
          <div className="settings-group">
            <Setting
              title={t('What Watchbit itself uses')}
              note={t('{0} of memory and {1} of the processor, with this window. Without the window, it is much less.', formatBytes(own.memory), formatPercent(own.cpu))}
            />
          </div>
        )}
      </>
    )
  },
}
