import { Plus, Shield, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { backend } from '../backend'
import type { App, StartupEntry } from '../backend/types'
import { formatBytes } from '../lib/format'
import { many, t } from '../lib/lang'
import { AppIcon } from '../ui/AppIcon'
import { Nothing } from '../ui/Nothing'
import { runAllowed } from '../ui/Permission'
import { Switch } from '../ui/Setting'
import { run } from '../ui/run'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'
import { AddDialog } from './AddDialog'

/** What starts with Windows. Switching something off does not delete it. */
export function StartupPage({ apps }: { apps: App[] }) {
  const { answer: list, again } = useAsk(() => backend.startup(), '')
  const [busy, setBusy] = useState('')
  const [adding, setAdding] = useState(false)
  const memory = new Map(apps.map((app) => [app.id, app.memory]))
  const on = list?.filter((entry) => entry.on) ?? []
  const uses = [...new Set(on.map(({ app }) => app))].reduce((sum, app) => sum + (memory.get(app) ?? 0), 0)
  const change = async (entry: StartupEntry, next: boolean): Promise<void> => {
    setBusy(entry.id)
    await runAllowed(t('{0} starts for all accounts of this computer, so only an administrator can change that.', entry.title), (admin) => backend.switchStartup(entry.id, next, admin))
    setBusy('')
    again()
  }
  const rows = (title: string, some: StartupEntry[]) =>
    some.length > 0 && (
      <section>
        <h2 className="section-title plain">{title}</h2>
        {some.map((entry) => (
          <div key={entry.id} className="row row-line startup-line">
            <AppIcon id={entry.app} size={24} />
            <div className="row-text">
              <h3 title={entry.path}>
                {entry.title}
                {entry.everyone && <Shield size={13} aria-label={t('For all accounts. Windows asks for permission.')} />}
              </h3>
              <p>{entry.missing ? t('Its file is not there any more, so it does nothing.') : entry.maker || entry.path}</p>
            </div>
            <span className="quiet number">{memory.has(entry.app) && t('{0} now', formatBytes(memory.get(entry.app)!))}</span>
            {entry.added && (
              <button
                className="icon-button" aria-label={t('Remove {0} from the list', entry.title)} title={t('Remove from the list. The app itself stays.')}
                onClick={() => void run(() => backend.removeStartup(entry.id)).then(again)}
              >
                <Trash2 size={15} />
              </button>
            )}
            <Switch label={t('Start {0} with Windows', entry.title)} checked={busy === entry.id ? !entry.on : entry.on} onChange={(next) => void change(entry, next)} />
          </div>
        ))}
      </section>
    )
  return (
    <>
      <Titlebar title={t('Startup')} />
      <div className="scroll">
        <div className="page">
          {list?.length === 0 && (
            <Nothing title={t('Nothing starts with Windows')}>
              <AddButton onClick={() => setAdding(true)} />
            </Nothing>
          )}
          {list && list.length > 0 && (
            <>
              <div className="headline">
                <div>
                  <h2>{on.length ? many(on.length, '{0} program starts with Windows', '{0} programs start with Windows') : t('Nothing starts with Windows')}</h2>
                  <p>
                    {uses > 0 && `${t('They use {0} of memory right now.', formatBytes(uses))} `}
                    {t('What you switch off still works when you open it yourself.')}
                  </p>
                </div>
                <AddButton onClick={() => setAdding(true)} />
              </div>
              {rows(t('On'), on)}
              {rows(t('Off'), list.filter((entry) => !entry.on))}
            </>
          )}
        </div>
      </div>
      {adding && <AddDialog onAdded={again} onClose={() => setAdding(false)} />}
    </>
  )
}

const AddButton = ({ onClick }: { onClick: () => void }) => (
  <button className="button" onClick={onClick}>
    <Plus size={16} aria-hidden /> {t('Add app')}
  </button>
)
