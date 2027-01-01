import { type KeyboardEvent, type ReactNode, useId, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import { backKey, onKey } from '../lib/lang'

interface Props {
  /** What the button shows. */
  trigger: ReactNode
  className: string
  panelClassName: string
  label?: string
  title?: string
  /** For a button that shows whether something is on. */
  pressed?: boolean
  /** For a panel to choose one thing from. */
  role?: 'listbox'
  children: (close: () => void) => ReactNode
}

/** A button with a panel that opens next to it and closes on Escape or a click elsewhere. */
export function Popover({
  trigger,
  className,
  panelClassName,
  label,
  title,
  pressed,
  role,
  children,
}: Props) {
  const id = useId()
  const anchor = `--anchor-${id.replace(/\W/g, '')}`
  const panel = useRef<HTMLDivElement>(null)
  // A list has many of these, so what is in them is only made when they open.
  const [open, setOpen] = useState(false)

  const keyDown = (event: KeyboardEvent): void => {
    const { key } = event
    // A panel inside this one has already used it.
    if (event.target instanceof HTMLInputElement) return
    if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return
    const controls = [...(panel.current?.querySelectorAll('button') ?? [])]
    const at = controls.indexOf(document.activeElement as HTMLButtonElement)
    const after = [...controls.slice(at + 1), ...controls.slice(0, at + 1)]
    const next =
      key === 'ArrowDown' || key === onKey
        ? after[0]
        : key === 'ArrowUp' || key === backKey
          ? controls.at(at < 0 ? -1 : at - 1)
          : key === 'Home'
            ? controls[0]
            : key === 'End'
              ? controls.at(-1)
              : key.length === 1 && key !== ' '
                ? after.find(({ innerText }) => innerText.trim().toLowerCase().startsWith(key.toLowerCase()))
                : undefined
    if (!next) return
    event.preventDefault()
    next.focus()
  }

  return (
    <>
      <button
        type="button"
        className={className}
        role={role && 'combobox'}
        aria-label={label}
        title={title}
        data-pressed={pressed || undefined}
        popoverTarget={id}
        style={{ anchorName: anchor }}
        onKeyDown={(event) => {
          if (!role || (event.key !== 'ArrowDown' && event.key !== 'ArrowUp')) return
          event.preventDefault()
          event.currentTarget.click()
        }}
      >
        {trigger}
      </button>
      <div
        ref={panel}
        id={id}
        popover="auto"
        role={role}
        aria-label={role && open ? label : undefined}
        className={`panel ${panelClassName}`}
        style={{ positionAnchor: anchor }}
        onBeforeToggle={(event) => event.newState === 'open' && flushSync(() => setOpen(true))}
        onToggle={(event) => {
          if (event.newState === 'open') {
            const chosen = panel.current?.querySelector<HTMLElement>('[aria-selected="true"]')
            ;(chosen ?? panel.current?.querySelector('button'))?.focus()
          }
          // It still fades out.
          else setTimeout(() => panel.current?.matches(':popover-open') || setOpen(false), 200)
        }}
        onKeyDown={keyDown}
      >
        {open && children(() => panel.current?.hidePopover())}
      </div>
    </>
  )
}
