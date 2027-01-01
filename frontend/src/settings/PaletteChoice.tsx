import { Check } from 'lucide-react'
import type { Palette } from '../backend/types'
import { PALETTES } from '../lib/palettes'
import { t } from '../lib/lang'

/** The themes as small pictures of Watchbit, each drawn in its own colours. */
export function PaletteChoice(props: { value: Palette; onChange: (value: Palette) => void }) {
  return (
    <fieldset className="palettes">
      <legend>{t('Theme')}</legend>
      {(Object.keys(PALETTES) as Palette[]).map((key) => (
        <label key={key} className="palette" data-palette={key}>
          <span className="palette-picture" aria-hidden>
            <span className="palette-side">
              <i />
              <i />
              <i />
            </span>
            <span className="palette-page">
              <span className="palette-hero">
                <i />
                <b />
              </span>
              {[0.8, 0.45].map((part) => (
                <span key={part} className="palette-row">
                  <i />
                  <span>
                    <i style={{ scale: `${part} 1` }} />
                  </span>
                </span>
              ))}
            </span>
          </span>
          <span className="palette-name">
            <input
              type="radio"
              name="palette"
              checked={props.value === key}
              onChange={() => props.onChange(key)}
            />
            {PALETTES[key]}
            <Check size={15} aria-hidden />
          </span>
        </label>
      ))}
    </fieldset>
  )
}
