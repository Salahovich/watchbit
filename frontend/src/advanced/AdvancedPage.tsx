import { backend } from '../backend'
import type { AppState } from '../backend/types'
import { adviceOf } from '../lib/advice'
import { many, t } from '../lib/lang'
import { Titlebar } from '../ui/Titlebar'
import { useAsk } from '../ui/useAsk'
import { usePulse } from '../ui/usePulse'
import { AdviceList } from './AdviceList'
import { Computer } from './Computer'
import { Connection } from './Connection'
import { Games } from './Games'
import { Heat } from './Heat'
import { Storage } from './Storage'

/** How well the computer is, in words that do not need an expert. */
export function AdvancedPage({ state: { live, machine } }: { state: AppState }) {
  const pulse = usePulse(10)
  const { answer, again } = useAsk(() => backend.advanced(), String(pulse))
  const list = answer ? adviceOf(answer) : []
  const serious = list.filter((advice) => advice.serious)
  return (
    <>
      <Titlebar title={t('Advanced')} />
      <div className="scroll">
        <div className="page">
          {answer && (
            <>
              <div className="headline">
                <div>
                  <h2>{serious[0] ? serious[0].title : list.length ? many(list.length, '{0} thing could be better', '{0} things could be better') : t('This computer is in good shape')}</h2>
                  <p>{serious.length ? (list.length > serious.length ? t('See to this first. The rest can wait.') : t('See to this first.')) : list.length ? t('None of it has to be done. Each one says what it is good for.') : t('The disks are healthy, and nothing runs slower than it could.')}</p>
                </div>
              </div>
              <div className="cards">
                <AdviceList list={list} />
                <Heat live={live} machine={machine} advanced={answer} again={again} />
                <Connection live={live} />
                <Games live={live} frames={answer.sensors.frames} again={again} />
                <Storage disks={answer.disks} volumes={answer.volumes} />
                <Computer live={live} machine={machine} advanced={answer} />
              </div>
            </>
          )}
        </div>
      </div>
    </>
  )
}
