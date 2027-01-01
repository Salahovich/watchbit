import { backend } from '../backend'
import type { UpdateStatus } from '../backend/types'
import { t } from '../lib/lang'
import { Dialog } from './Dialog'
import { run } from './run'

interface Props {
  status: UpdateStatus
  onClose: () => void
}

/** Shows the release notes for a ready update and lets the person restart to install it. */
export function UpdateDialog({ status, onClose }: Props) {
  const version = status.version ?? ''
  return (
    <Dialog title={t('Watchbit {0} is ready', version)} onClose={onClose}>
      {(close) => (
        <div className="update-body">
          {status.notes.length > 0 && (
            <ul className="update-notes">
              {status.notes.map((line, index) => (
                <li key={index}>{line}</li>
              ))}
            </ul>
          )}
          <p className="note">{t('Watchbit closes and opens again in a few seconds. Your work continues after that.')}</p>
          <div className="dialog-actions">
            <button type="button" className="button" onClick={close}>
              {t('Later')}
            </button>
            <button
              type="button"
              className="button button-primary"
              data-focus
              onClick={() => void run(() => backend.restartToUpdate())}
            >
              {t('Restart now')}
            </button>
          </div>
        </div>
      )}
    </Dialog>
  )
}
