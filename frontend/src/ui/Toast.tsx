import { Check, CircleAlert, X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { t } from '../lib/lang'

interface Message {
  text: string
  problem: boolean
}

let show: ((message: Message) => void) | undefined
let hide: (() => void) | undefined

/** Says for a moment that something worked which cannot be seen otherwise. */
export const say = (text: string): void => show?.({ text, problem: false })

/** Says what went wrong, long enough to read it. */
export const complain = (text: string): void => show?.({ text, problem: true })

/** Takes back a complaint, because what was wrong is right now. */
export const forgive = (): void => hide?.()

export const copy = async (text: string, what: string): Promise<void> => {
  await navigator.clipboard.writeText(text)
  say(t('{0} copied', what))
}

/** Where messages appear. The app has one of these. */
export function Toast() {
  const place = useRef<HTMLDivElement>(null)
  const [message, setMessage] = useState<Message & { key: number }>()
  const [gone, setGone] = useState(false)

  useEffect(() => {
    show = (next) => {
      setGone(false)
      setMessage((last) => ({ ...next, key: (last?.key ?? 0) + 1 }))
    }
    hide = () => setGone(true)
    return () => void (show = hide = undefined)
  }, [])

  useEffect(() => {
    if (!message) return
    // Shown again, so that it is above a dialog that opened in between.
    place.current?.hidePopover()
    place.current?.showPopover()
    const timer = setTimeout(() => setGone(true), message.problem ? 6000 : 2000)
    return () => clearTimeout(timer)
  }, [message])

  return (
    <div ref={place} popover="manual" className="toast-place" role={message?.problem ? 'alert' : 'status'}>
      {message && (
        <div
          key={message.key}
          className="toast"
          data-problem={message.problem || undefined}
          data-gone={gone || undefined}
        >
          {message.problem ? <CircleAlert size={16} aria-hidden /> : <Check size={15} aria-hidden />}
          <span>{message.text}</span>
          {message.problem && (
            <button
              type="button"
              className="icon-button"
              aria-label={t('Dismiss')}
              onClick={() => setGone(true)}
            >
              <X size={14} />
            </button>
          )}
        </div>
      )}
    </div>
  )
}
