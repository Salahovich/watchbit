/** Puts values into a text. {0} is the first one. All texts of the interface go through here. */
export const t = (text: string, ...values: (string | number)[]): string =>
  text.replace(/\{(\d)\}/g, (_, index: string) => String(values[Number(index)]))

/** One text for one thing, and another one for every other number. {0} is the number. */
export const many = (count: number, one: string, other: string): string =>
  t(count === 1 ? one : other, count.toLocaleString('en'))

/** The keys that go on and back in a list. */
export const onKey = 'ArrowRight'
export const backKey = 'ArrowLeft'
