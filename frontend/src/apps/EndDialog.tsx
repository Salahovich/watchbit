import type { App } from '../backend/types'
import { formatBytes } from '../lib/format'
import { many, t } from '../lib/lang'
import { Dialog } from '../ui/Dialog'

/** Ending cannot be taken back, so it says first what gets lost. */
export function EndDialog({ app, onEnd, onClose }: { app: App; onEnd: () => void; onClose: () => void }) {
  return (
    <Dialog title={t('End {0}?', app.name)} onClose={onClose}>
      {(close) => (
        <>
          <p className="dialog-text">
            {t('What is not saved in it is lost. {0} at once, and {1} of memory become free.', many(app.processes, '{0} process ends', '{0} processes end'), formatBytes(app.memory))}
          </p>
          <div className="dialog-actions">
            <button className="button" autoFocus onClick={close}>
              {t('Cancel')}
            </button>
            <button
              className="button button-danger"
              onClick={() => {
                close()
                onEnd()
              }}
            >
              {t('End now')}
            </button>
          </div>
        </>
      )}
    </Dialog>
  )
}
