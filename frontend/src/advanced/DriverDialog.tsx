import { ExternalLink } from 'lucide-react'
import { backend } from '../backend'
import { t } from '../lib/lang'
import { Dialog } from '../ui/Dialog'
import { run } from '../ui/run'

/** Watchbit does not install a driver by itself. It says which one, and why. */
export function DriverDialog({ onClose }: { onClose: () => void }) {
  return (
    <Dialog title={t('This needs a small driver')} onClose={onClose}>
      {(close) => (
        <>
          <div className="dialog-text steps">
            <p>{t('Windows gives the temperature of the processor only to a driver. Watchbit uses PawnIO, which is free, open source and signed. LibreHardwareMonitor uses it, too.')}</p>
            <ol>
              <li>{t('Download PawnIO from its website, and install it.')}</li>
              <li>{t('Come back to this page, and choose Show temperature again.')}</li>
            </ol>
            <p className="note">{t('A driver is a part of Windows then, so only get it from this website. You can uninstall it like any app.')}</p>
          </div>
          <div className="dialog-actions">
            <button className="button" onClick={close}>
              {t('Cancel')}
            </button>
            <button
              className="button button-primary"
              data-focus
              onClick={() => {
                void run(() => backend.open('driver'))
                close()
              }}
            >
              <ExternalLink size={15} aria-hidden /> {t('Open pawnio.eu')}
            </button>
          </div>
        </>
      )}
    </Dialog>
  )
}
