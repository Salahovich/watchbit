import { useContext } from 'react'
import type { Load } from '../backend/types'
import { comma } from '../lib/lang'
import { levelOf, textOf, type Whole } from '../lib/load'
import type { Metric } from '../lib/page'
import { METRICS, PAIRS } from './metrics'
import { Units } from './Units'

interface Props {
  metric: Metric
  load: Load
  whole: Whole
  /** The list is sorted by it. */
  by?: boolean
}

/** One value in a list of apps, on a colour that says how much it is: grey, orange or red. */
export function Cell({ metric, load, whole, by }: Props) {
  const { percent } = useContext(Units)
  const text = (key: keyof Load): string => textOf(key, load[key], whole, percent)
  const level = levelOf(metric, load[metric], whole)
  const pair = PAIRS[metric]
  return (
    <span role="cell" className="heat" data-level={level} data-by={by || undefined} title={`${METRICS[metric].name}: ${pair ? pair.map(({ key, name }) => `${name} ${textOf(key, load[key], whole, !percent)}`).join(comma) : textOf(metric, load[metric], whole, !percent)}`}>
      {pair && level !== 'none'
        ? pair.map(({ key, name, icon: Icon }) => (
            <span key={key} className="heat-part">
              <Icon size={11} aria-label={name} />
              {text(key)}
            </span>
          ))
        : text(metric)}
    </span>
  )
}
