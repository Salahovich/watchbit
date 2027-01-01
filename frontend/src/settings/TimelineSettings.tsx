import { useState } from 'react'
import { backend } from '../backend'
import { formatBytes, formatDay } from '../lib/format'
import { t } from '../lib/lang'
import { Dialog } from '../ui/Dialog'
import { run } from '../ui/run'
import { Segments, Setting } from '../ui/Setting'
import { useAsk } from '../ui/useAsk'
import type { SectionProps } from './SettingsPage'

const DAYS = { '7': t('7 days'), '30': t('30 days'), '90': t('90 days'), '365': t('A year') }

export function TimelineSettings({ state: { settings }, save }: SectionProps) {
  const { answer, again } = useAsk(() => backend.timelineSize(), String(settings.keepDays))
  const [asks, setAsks] = useState(false)
  return (
    <>
      <Setting title={t('Keep')} note={t('Older days are deleted. A day takes about 2 MB.')}>
        <Segments label={t('Keep')} options={DAYS} value={String(settings.keepDays) as keyof typeof DAYS} onChange={(days) => save({ keepDays: Number(days) })} />
      </Setting>
      <Setting
        title={t('Delete the timeline')}
        note={answer?.since ? t('{0} since {1}. It has the names of your apps and what they used, nothing else.', formatBytes(answer.bytes), formatDay(answer.since * 1000)) : t('It is empty.')}
      >
        <button className="button button-red" disabled={!answer?.since} onClick={() => setAsks(true)}>
          {t('Delete')}
        </button>
      </Setting>
      {asks && (
        <Dialog title={t('Delete the timeline?')} onClose={() => setAsks(false)}>
          {(close) => (
            <>
              <p className="dialog-text">{t('All days are deleted for good. A new timeline begins right away.')}</p>
              <div className="dialog-actions">
                <button className="button" autoFocus onClick={close}>
                  {t('Cancel')}
                </button>
                <button
                  className="button button-danger"
                  onClick={() => {
                    close()
                    void run(() => backend.forgetTimeline()).then(again)
                  }}
                >
                  {t('Delete')}
                </button>
              </div>
            </>
          )}
        </Dialog>
      )}
    </>
  )
}
