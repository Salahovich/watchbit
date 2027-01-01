import { ShieldAlert } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { NeedsPermission } from '../backend/permission'
import { t } from '../lib/lang'
import { Dialog } from './Dialog'
import { run } from './run'
import { complain } from './Toast'

interface Question {
  why: string
  answer: (yes: boolean) => void
}

let ask: ((question: Question) => void) | undefined

/** Says why an administrator is needed, before Windows asks. Resolves to whether the person wants to go on. */
export const askPermission = (why: string): Promise<boolean> => new Promise((answer) => (ask ? ask({ why, answer }) : answer(false)))

/** Runs an action. When Windows only lets an administrator do it, the person is asked, and it runs again with that right. */
export async function runAllowed(why: string, action: (admin: boolean) => Promise<unknown>): Promise<boolean> {
  try {
    await action(false)
    return true
  } catch (reason) {
    if (reason instanceof NeedsPermission) return (await askPermission(why)) && run(() => action(true))
    complain((reason as Error).message)
    return false
  }
}

/** Where the question appears. The app has one of these. */
export function Permission() {
  const [question, setQuestion] = useState<Question>()
  const yes = useRef(false)
  useEffect(() => {
    ask = (next) => {
      yes.current = false
      setQuestion(next)
    }
    return () => void (ask = undefined)
  }, [])
  if (!question) return null
  return (
    <Dialog
      title={t('This needs an administrator')}
      onClose={() => {
        setQuestion(undefined)
        question.answer(yes.current)
      }}
    >
      {(close) => (
        <>
          <div className="permission">
            <ShieldAlert size={22} aria-hidden />
            <div>
              <p>{question.why}</p>
              <p className="note">{t('When you continue, Windows asks you to allow it. Watchbit uses the permission for this only.')}</p>
            </div>
          </div>
          <div className="dialog-actions">
            <button className="button" onClick={close}>
              {t('Cancel')}
            </button>
            <button
              className="button button-primary"
              data-focus
              onClick={() => {
                yes.current = true
                close()
              }}
            >
              {t('Continue')}
            </button>
          </div>
        </>
      )}
    </Dialog>
  )
}
