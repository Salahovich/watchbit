import { FolderOpen, Search } from 'lucide-react'
import { useState } from 'react'
import { backend } from '../backend'
import { t } from '../lib/lang'
import { AppIcon } from '../ui/AppIcon'
import { Dialog } from '../ui/Dialog'
import { run } from '../ui/run'
import { say } from '../ui/Toast'
import { useAsk } from '../ui/useAsk'

/** Any app of the start menu, or any other program, can start with Windows. */
export function AddDialog({ onAdded, onClose }: { onAdded: () => void; onClose: () => void }) {
  const { answer: list } = useAsk(() => backend.startupChoices(), '')
  const [text, setText] = useState('')
  const wanted = text.trim().toLowerCase()
  const shown = list?.filter(({ name }) => name.toLowerCase().includes(wanted))
  return (
    <Dialog title={t('Start an app with Windows')} onClose={onClose} className="add-dialog">
      {(close) => {
        const add = async (key: string, name: string): Promise<void> => {
          if (!(await run(() => backend.addStartup(key, name)))) return
          say(t('{0} starts with Windows from now on', name))
          onAdded()
          close()
        }
        const pick = async (): Promise<void> => {
          let chosen = false
          if (!(await run(async () => (chosen = await backend.pickStartup()))) || !chosen) return
          say(t('It starts with Windows from now on'))
          onAdded()
          close()
        }
        return (
          <>
            <label className="box search-box">
              <Search size={15} aria-hidden />
              <input type="text" data-focus placeholder={t('Search')} aria-label={t('Search')} spellCheck={false} value={text} onChange={(event) => setText(event.target.value)} />
            </label>
            <div className="add-list">
              {!list && <p className="quiet">{t('Looking through the start menu…')}</p>}
              {shown?.map(({ key, name, app }) => (
                <button key={key} className="row" onClick={() => void add(key, name)}>
                  <AppIcon id={app} size={24} />
                  <span>{name}</span>
                </button>
              ))}
              {shown?.length === 0 && <p className="quiet">{t('Nothing found. You can choose its file instead.')}</p>}
            </div>
            <div className="dialog-actions">
              <button className="button button-quiet" onClick={() => void pick()}>
                <FolderOpen size={15} aria-hidden /> {t('Choose a file…')}
              </button>
              <button className="button" onClick={close}>
                {t('Cancel')}
              </button>
            </div>
          </>
        )
      }}
    </Dialog>
  )
}
