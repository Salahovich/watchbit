import { X } from 'lucide-react'
import { useContext, useRef } from 'react'
import type { Process } from '../backend/types'
import { formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { textOf, type Whole } from '../lib/load'
import { PAIRS } from '../ui/metrics'
import { Units } from '../ui/Units'
import { useFarewell } from '../ui/useLeaving'

/** One process of an app. Windows only tells for whole apps what goes through the network. */
export function ProcessRow({ process, whole, leaving, onEnd }: { process: Process; whole: Whole; leaving: boolean; onEnd?: () => void }) {
  const row = useRef<HTMLLIElement>(null)
  const { percent } = useContext(Units)
  useFarewell(row, leaving)
  const { pid, name, since } = process
  return (
    <li ref={row} inert={leaving}>
      <span title={t('Since {0}', formatWhen(since))}>
        {name} <small>{pid}</small>
      </span>
      {(['cpu', 'memory', 'gpu', 'gpuMemory'] as const).map((key) => (
        <span key={key}>{textOf(key, process[key], whole, percent)}</span>
      ))}
      <span>
        {PAIRS.disk!.map(({ key, name: way, icon: Icon }) => (
          <span key={key} className="heat-part">
            <Icon size={11} aria-label={way} />
            {textOf(key, process[key as 'read' | 'wrote'], whole, percent)}
          </span>
        ))}
      </span>
      {onEnd ? (
        <button className="icon-button" aria-label={t('End process {0}', pid)} title={t('End only this process')} onClick={onEnd}>
          <X size={14} />
        </button>
      ) : (
        <span />
      )}
    </li>
  )
}
