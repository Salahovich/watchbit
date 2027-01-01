import { parseSync } from 'rolldown/utils'
import { afterEach, describe, expect, it, test, vi } from 'vitest'
import own from '../../../internal/lang/ar/interface.json'

/** Which of its arguments is the key. The forms after a number all belong to the last one. */
const KEY_AT = new Map([['t', 0], ['many', 2]])

interface Node {
  type?: string
  callee?: { name?: string }
  arguments?: { type: string; value?: unknown }[]
}

/** Every text that the interface asks a translation for. */
function textsOf(files: Record<string, string>): { texts: Set<string>; unclear: string[] } {
  const texts = new Set<string>()
  const unclear: string[] = []
  const walk = (node: unknown, file: string): void => {
    if (!node || typeof node !== 'object') return
    const { type, callee, arguments: given } = node as Node
    const at = type === 'CallExpression' ? KEY_AT.get(callee?.name ?? '') : undefined
    if (at !== undefined && given) {
      const value = given[at]?.value
      if (typeof value === 'string') texts.add(value)
      else unclear.push(`${file}: ${callee!.name}`)
    }
    for (const part of Object.values(node)) walk(part, file)
  }
  for (const [file, code] of Object.entries(files)) walk(parseSync(file, code).program, file)
  return { texts, unclear }
}

const { texts, unclear } = textsOf(
  import.meta.glob<string>(
    // The list itself hands the texts of others on.
    ['../**/*.ts', '../**/*.tsx', '!../**/*.test.*', '!./lang.ts'],
    { query: '?raw', import: 'default', eager: true },
  ),
)
const words = own as Record<string, string | Record<string, string>>

test('every text of the interface is written where it is translated', () => {
  expect(unclear).toEqual([])
})

test('every text of the interface has an Arabic one', () => {
  expect([...texts].filter((text) => !words[text])).toEqual([])
  expect(Object.keys(words).filter((text) => !texts.has(text))).toEqual([])
})

const holes = (text: string): string[] => [...new Set(text.match(/\{\d\}/g))].sort()

test('a translation has all values of the text', () => {
  for (const [text, forms] of Object.entries(words)) {
    // Arabic has a word of its own for one and for two of something.
    if (typeof forms === 'string') expect(holes(forms), text).toEqual(holes(text))
    else {
      const { one, two, ...others } = forms
      for (const form of Object.values(others)) expect(holes(form), text).toEqual(holes(text))
      for (const form of [one, two])
        if (form) expect(holes(text), text).toEqual(expect.arrayContaining(holes(form)))
    }
  }
})

describe('in Arabic', () => {
  const load = async () => {
    vi.stubGlobal('localStorage', { getItem: () => 'ar' })
    vi.resetModules()
    return { ...(await import('./lang')), ...(await import('./format')) }
  }
  afterEach(() => vi.unstubAllGlobals())

  it('chooses the form for a number', async () => {
    const { many, rtl } = await load()
    const apps = (count: number): string => many(count, '{0} app', '{0} apps')
    expect(rtl).toBe(true)
    expect([1, 2, 3, 11, 1000].map(apps)).toEqual(['تطبيق واحد', 'تطبيقان', '\u20683\u2069 تطبيقات', '\u206811\u2069 تطبيقًا', '\u20681,000\u2069 تطبيق'])
  })
  it('keeps sizes and dates readable', async () => {
    const { formatBytes, formatPercent, formatDay, roundText } = await load()
    expect(formatBytes(2 * 1024 ** 3)).toBe('\u20682.00\u00a0GB\u2069')
    expect(roundText(formatBytes(2 * 1024 ** 3))).toBe('\u20682\u00a0GB\u2069')
    expect(formatPercent(45)).toBe('\u206845%\u2069')
    expect(formatDay(new Date(2026, 0, 5).getTime())).toMatch(/^\u20685 يناير 2026\u2069$/)
  })
  it('translates what the engine says', async () => {
    const { say, sayName } = await load()
    expect(say('Node.js uses more and more memory')).toBe('يستهلك \u2068Node.js\u2069 ذاكرة أكثر فأكثر')
    expect(say('It starts again on January 5.')).toBe('تتجدد يوم \u2068\u20685\u2069 يناير\u2069.')
    expect(say('Something from Windows')).toBe('Something from Windows')
    expect([sayName('Windows kernel'), sayName('Tunes'), sayName('constructor')]).toEqual(['نواة Windows', 'Tunes', 'constructor'])
  })
  it('reads the digits of an Arabic keyboard', async () => {
    const { plainDigits } = await load()
    expect([plainDigits('٢٥٠'), plainDigits('٢٫٥'), plainDigits('2,5')]).toEqual(['250', '2.5', '2.5'])
  })
})
