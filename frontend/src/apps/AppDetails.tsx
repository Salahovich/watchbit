import { CircleX, FolderOpen, X } from 'lucide-react'
import { useMemo, useState } from 'react'
import { backend } from '../backend'
import type { App } from '../backend/types'
import { t } from '../lib/lang'
import type { Whole } from '../lib/load'
import { runAllowed } from '../ui/Permission'
import { run } from '../ui/run'
import { Setting, Switch } from '../ui/Setting'
import { useAsk } from '../ui/useAsk'
import { useLeaving } from '../ui/useLeaving'
import { usePulse } from '../ui/usePulse'
import { ProcessRow } from './ProcessRow'

const FEW = 6

export function AppDetails({ app, whole, onEnd }: { app: App; whole: Whole; onEnd: () => void }) {
  const pulse = usePulse(2)
  const { answer, again } = useAsk(() => backend.details(app.id), `${app.id} ${pulse}`)
  const [all, setAll] = useState(false)
  const processes = useMemo(() => (answer?.processes ?? []).map((one) => ({ ...one, id: `${one.pid} ${one.since}` })), [answer])
  const { all: listed, leaving } = useLeaving(processes)
  if (!answer) return <div className="app-details" />
  const { path, maker, known, windows } = answer
  const sorted = [...listed].sort((a, b) => b.memory - a.memory)
  const rows = all ? sorted : sorted.slice(0, FEW + leaving.size)
  return (
    <div className="app-details">
      <div className="app-about">
        <p>{known || (maker ? t('Made by {0}.', maker) : t('Its file does not say who has made it.'))}</p>
        {path && <p className="path-end" title={path}>&lrm;{path}</p>}
      </div>
      <div className="app-actions">
        {windows > 0 && !app.stays && (
          <button className="button" onClick={() => void runAllowed(t('{0} runs with the rights of an administrator, so only one can close its windows.', app.name), (admin) => backend.closeWindows(app.id, admin)).then(again)}>
            <X size={15} aria-hidden /> {t('Close windows')}
          </button>
        )}
        {!app.stays && (
          <button className="button button-red" onClick={onEnd}>
            <CircleX size={15} aria-hidden /> {t('End now')}
          </button>
        )}
        {path && (
          <button className="button button-quiet" onClick={() => void run(() => backend.show(app.id))}>
            <FolderOpen size={15} aria-hidden /> {t('Show file')}
          </button>
        )}
      </div>
      {!app.stays && (
        <Setting title={t('Efficiency mode')} note={t('It only gets what other apps do not need. It becomes slower, and everything else stays quick.')}>
          <Switch label={t('Efficiency mode')} checked={app.calm} onChange={(on) => void runAllowed(t('{0} runs with the rights of an administrator, so only one can change how it runs.', app.name), (admin) => backend.calm(app.id, on, admin))} />
        </Setting>
      )}
      {processes.length > 1 && (
        <ul className="processes">
          {rows.map((one) => (
            <ProcessRow key={one.id} process={one} whole={whole} leaving={leaving.has(one.id)} onEnd={app.stays ? undefined : () => void runAllowed(t('{0} runs with the rights of an administrator, so only one can end it.', one.name), (admin) => backend.endProcess(app.id, one.pid, admin)).then(again)} />
          ))}
          {processes.length > FEW && (
            <li>
              <button className="text-button" onClick={() => setAll(!all)}>
                {all ? t('Show less') : t('Show all {0}', processes.length)}
              </button>
            </li>
          )}
        </ul>
      )}
    </div>
  )
}
