import { X } from 'lucide-react'
import { MOVE, SETTLE, still } from '../lib/motion'
import {
  type ReactNode,
  type Ref,
  type RefObject,
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
} from 'react'
import { t } from '../lib/lang'

export interface DialogControl {
  close: () => void
  /** Closes, while its icons with data-flies go to these elements, such as the rows it has made. */
  closeInto: (targets: HTMLElement[]) => void
}

interface Props {
  title: string
  onClose: () => void
  className?: string
  /** Keeps it open while something is going on that the person has to see. */
  locked?: boolean
  control?: Ref<DialogControl>
  /** Gets the function that closes the dialog with its animation. */
  children: (close: () => void) => ReactNode
}

const FLIGHT = { duration: 420, easing: 'cubic-bezier(0.45, 0, 0.1, 1)' }

/** Copies of the icons fly over everything, and the real ones appear when they land. */
function fly(icons: Element[], targets: HTMLElement[]): void {
  const sky = document.createElement('div')
  sky.className = 'sky'
  sky.popover = 'manual'
  document.body.append(sky)
  sky.showPopover()
  targets.forEach((target, index) => {
    const icon = icons[index]
    if (!icon) return
    const [from, to] = [icon.getBoundingClientRect(), target.getBoundingClientRect()]
    if (to.bottom < 0 || to.top > innerHeight) return
    const copy = icon.cloneNode(true) as HTMLElement
    Object.assign(copy.style, { left: `${from.x}px`, top: `${from.y}px` })
    sky.append(copy)
    const delay = index * 45
    const end = `translate(${to.x - from.x}px, ${to.y - from.y}px) scale(${to.width / from.width})`
    copy.animate({ transform: ['none', end] }, { ...FLIGHT, delay, fill: 'both' })
    const landed = delay + FLIGHT.duration
    copy.animate({ opacity: [1, 0] }, { duration: 1, delay: landed, fill: 'forwards' })
    target.animate({ opacity: [0, 0] }, landed)
    target.animate({ transform: ['scale(1.16)', 'none'] }, { ...SETTLE, delay: landed })
  })
  setTimeout(() => sky.remove(), FLIGHT.duration + 45 * targets.length + 100)
}

/** Waits for the animations of the dialog and its backdrop, but not for those inside it. */
async function settle(dialog: HTMLDialogElement): Promise<void> {
  const own = dialog
    .getAnimations({ subtree: true })
    .filter(({ effect }) => effect instanceof KeyframeEffect && effect.target === dialog)
  // A hidden window does not run animations to their end.
  const enough = new Promise((resolve) => setTimeout(resolve, 600))
  await Promise.race([Promise.allSettled(own.map(({ finished }) => finished)), enough])
}

/** Whether a Shut in it opens or closes. The size follows that by itself. */
const isFolding = (element: HTMLElement): boolean =>
  element
    .getAnimations({ subtree: true })
    .some(
      ({ effect }) =>
        effect instanceof KeyframeEffect && effect.target?.matches('.shut') && !effect.pseudoElement,
    )

/** Grows and shrinks to a new size instead of jumping there, after every change of what is in it. */
export function useSmoothSize(ref: RefObject<HTMLElement | null>): void {
  const last = useRef<{ width: number; height: number; move?: Animation }>(undefined)
  useLayoutEffect(() => {
    const element = ref.current!
    if (isFolding(element)) return
    const before = last.current
    const size = () => ({ width: element.offsetWidth, height: element.offsetHeight })
    const shown = before?.move?.playState === 'running' ? size() : before
    before?.move?.cancel()
    const next = size()
    last.current = next
    if (!shown?.height || still.matches || element.dataset.closing) return
    if (Math.abs(shown.width - next.width) + Math.abs(shown.height - next.height) < 2) return
    const px = ({ width, height }: typeof next) => ({ width: `${width}px`, height: `${height}px` })
    last.current.move = element.animate([px(shown), px(next)], MOVE)
  })
  // It has no size before it is open, and what folds in it changes its size later.
  useEffect(() => {
    const element = ref.current!
    const keep = (): void => {
      if (last.current?.move?.playState === 'running') return
      last.current = { width: element.offsetWidth, height: element.offsetHeight }
    }
    keep()
    const observer = new ResizeObserver(keep)
    observer.observe(element)
    return () => observer.disconnect()
  }, [ref])
}

export function Dialog({ title, onClose, className, locked = false, control, children }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    ref.current?.showModal()
    // Left alone, the browser takes the first button, which closes the dialog.
    const first = ref.current?.querySelector<HTMLElement>('[data-focus]:not(:disabled)')
    ;(first ?? ref.current)?.focus()
  }, [])
  useSmoothSize(ref)

  const close = async (): Promise<void> => {
    const dialog = ref.current
    if (!dialog || dialog.dataset.closing) return
    dialog.dataset.closing = 'true'
    await settle(dialog)
    dialog.close()
  }

  const closeInto = (targets: HTMLElement[]): void => {
    const icons = [...(ref.current?.querySelectorAll('[data-flies] > *') ?? [])]
    if (!still.matches) fly(icons, targets)
    void close()
  }

  useImperativeHandle(control, () => ({ close, closeInto }))

  return (
    <dialog
      ref={ref}
      tabIndex={-1}
      className={className}
      aria-label={title}
      onClose={onClose}
      onCancel={(event) => {
        if (event.target !== ref.current) return
        event.preventDefault()
        if (!locked) void close()
      }}
      // The browser lets nobody stop the second Escape in a row, unless its key is stopped.
      onKeyDown={(event) => locked && event.key === 'Escape' && event.preventDefault()}
      onMouseDown={(event) => !locked && event.target === ref.current && void close()}
    >
      <div className="dialog-body">
        <header>
          <h2>{title}</h2>
          {!locked && (
            <button type="button" className="icon-button" aria-label={t('Close')} hidden={locked} onClick={() => void close()}>
              <X size={16} />
            </button>
          )}
        </header>
        {children(() => void close())}
      </div>
    </dialog>
  )
}
