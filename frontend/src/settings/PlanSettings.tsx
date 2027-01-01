import { useState } from 'react'
import { plainDigits, t } from '../lib/lang'
import { Select } from '../ui/Select'
import { Setting } from '../ui/Setting'
import type { SectionProps } from './SettingsPage'

const DAYS = Array.from({ length: 31 }, (_, i) => ({ value: i + 1, name: t('Day {0}', i + 1), short: String(i + 1) }))

export function PlanSettings({ state: { settings }, save }: SectionProps) {
  const [text, setText] = useState(settings.planGB ? String(settings.planGB) : '')
  const done = (): void => {
    const size = Number(plainDigits(text))
    const good = Number.isFinite(size) && size >= 0
    if (!good) setText(settings.planGB ? String(settings.planGB) : '')
    else if (size !== settings.planGB) save({ planGB: size })
  }
  return (
    <>
      <Setting title={t('Limit in a month')} note={t('What your provider lets you use. Leave it empty without a limit.')}>
        <label className="box">
          <input
            type="text"
            inputMode="decimal"
            aria-label={t('Limit in a month')}
            placeholder={t('No limit')}
            value={text}
            onChange={(event) => setText(event.target.value)}
            onBlur={done}
            onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
          />
          GB
        </label>
      </Setting>
      <Setting title={t('Starts again on')} note={t('The day of the month when the limit is new.')}>
        <Select label={t('Starts again on')} value={settings.renewalDay} choices={DAYS} onChange={(renewalDay) => save({ renewalDay })} />
      </Setting>
      <p className="settings-none">{t('Watchbit sees this computer only. Phones and other computers use the same plan, so less may be left than it says.')}</p>
    </>
  )
}
