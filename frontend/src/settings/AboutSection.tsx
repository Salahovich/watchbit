import { backend } from '../backend'
import type { AppState, Settings, UpdateStatus } from '../backend/types'
import { formatBytes, formatPercent, formatWhen } from '../lib/format'
import { many, say, t } from '../lib/lang'
import { Logo } from '../ui/Logo'
import { run } from '../ui/run'
import { Setting, Switch } from '../ui/Setting'

interface Props {
  state: AppState
  save: (changes: Partial<Settings>) => void
  update?: UpdateStatus
  onShowUpdate: () => void
}

function checkedAgo(checked: number): string {
  const seconds = Math.max(0, Math.floor((Date.now() - checked) / 1000))
  if (seconds < 60) return t('just now')
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return many(minutes, '{0} minute ago', '{0} minutes ago')
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return many(hours, '{0} hour ago', '{0} hours ago')
  return formatWhen(checked)
}

function statusTitle(update: UpdateStatus): string {
  if (update.ready && update.version) return t('Watchbit {0} is ready', update.version)
  if (update.looking && update.version && update.size > 0) return t('Getting Watchbit {0}', update.version)
  if (update.looking) return t('Looking for a newer version')
  return t('Updates')
}

function statusNote(update: UpdateStatus, autoUpdate: boolean): string {
  if (update.problem) return say(update.problem)
  if (update.looking && update.version && update.size > 0) {
    return t('{0} of {1}', formatBytes(update.received), formatBytes(update.size))
  }
  if (update.looking) return t('One moment.')
  if (update.ready) return autoUpdate ? t('It is installed when you quit, or now.') : t('It is installed when you restart.')
  if (update.checked) return t('You have the newest version. Last checked: {0}.', checkedAgo(update.checked))
  return t('Not checked yet.')
}

export function AboutSection({ state: { version, self, live, settings }, save, update, onShowUpdate }: Props) {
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
      {update?.possible && (
        <div className="settings-group">
          <Setting title={statusTitle(update)} note={statusNote(update, settings.autoUpdate)}>
            {update.ready ? (
              <div className="browser-actions">
                {update.notes.length > 0 && (
                  <button type="button" className="button" onClick={onShowUpdate}>
                    {t("What's new")}
                  </button>
                )}
                <button
                  type="button"
                  className="button button-primary"
                  onClick={() => void run(() => backend.restartToUpdate())}
                >
                  {t('Restart now')}
                </button>
              </div>
            ) : (
              <button
                type="button"
                className="button"
                disabled={update.looking}
                onClick={() => void run(() => backend.checkUpdate())}
              >
                {t('Check now')}
              </button>
            )}
          </Setting>
          <Setting
            title={t('Update by itself')}
            note={t('Looks twice a day, and installs a new version when you quit.')}
          >
            <Switch
              label={t('Update by itself')}
              checked={settings.autoUpdate}
              onChange={(autoUpdate) => save({ autoUpdate })}
            />
          </Setting>
        </div>
      )}
      {own && (
        <div className="settings-group">
          <Setting
            title={t('What Watchbit itself uses')}
            note={t(
              '{0} of memory and {1} of the processor, with this window. Without the window, it is much less.',
              formatBytes(own.memory),
              formatPercent(own.cpu),
            )}
          />
        </div>
      )}
    </>
  )
}
