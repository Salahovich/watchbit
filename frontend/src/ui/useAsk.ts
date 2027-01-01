import { useCallback, useEffect, useRef, useState } from 'react'
import { complain } from './Toast'

/** Asks the engine, and asks again when the key changes. The last answer stays until the next one is there. */
export function useAsk<Answer>(ask: () => Promise<Answer>, key: string): { answer?: Answer; again: () => void } {
  const [answer, setAnswer] = useState<Answer>()
  const latest = useRef(ask)
  latest.current = ask
  const turn = useRef(0)
  const again = useCallback(() => {
    const mine = ++turn.current
    latest
      .current()
      .then((next) => mine === turn.current && setAnswer(next))
      .catch((reason: Error) => mine === turn.current && complain(reason.message))
  }, [])
  useEffect(again, [again, key])
  return { answer, again }
}
