import { Check, ChevronDown } from 'lucide-react'
import { Popover } from './Popover'

interface Props<Value> {
  label: string
  value: Value
  /** With short names, they are in one row instead of a list. */
  choices: { value: Value; name: string; short?: string }[]
  onChange: (value: Value) => void
}

/** Shows the current choice, and opens the others in the same kind of menu as the rest of the app. */
export function Select<Value extends string | number>({ label, value, choices, onChange }: Props<Value>) {
  const inRow = choices.some(({ short }) => short)
  return (
    <Popover
      className="select"
      panelClassName={inRow ? 'menu choices choices-row' : 'menu choices'}
      label={label}
      title={label}
      role="listbox"
      trigger={
        <>
          <span>{choices.find((choice) => choice.value === value)?.name}</span>
          <ChevronDown size={14} aria-hidden />
        </>
      }
    >
      {(close) =>
        choices.map((choice) => (
          <button
            key={choice.value}
            type="button"
            role="option"
            aria-selected={choice.value === value}
            aria-label={choice.short && choice.name}
            title={choice.short && choice.name}
            onClick={() => {
              close()
              if (choice.value !== value) onChange(choice.value)
            }}
          >
            {choice.short ?? (
              <>
                <Check size={15} aria-hidden /> {choice.name}
              </>
            )}
          </button>
        ))
      }
    </Popover>
  )
}
