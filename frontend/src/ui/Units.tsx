import { createContext, useContext } from 'react'
import { t } from '../lib/lang'
import { Segments } from './Setting'

/** Whether values are written as percent, and how to change that. It is the same on all pages. */
export const Units = createContext({ percent: false, choose: (_percent: boolean): void => {} })

const OPTIONS = { values: t('Values'), percent: '%' }

export function UnitsSwitch() {
  const { percent, choose } = useContext(Units)
  return <Segments label={t('Show as')} options={OPTIONS} value={percent ? 'percent' : 'values'} onChange={(key) => choose(key === 'percent')} />
}
