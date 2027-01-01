import type { Language } from '../backend/types'
import engine from '../../../internal/lang/ar/engine.json'
import own from '../../../internal/lang/ar/interface.json'

/**
 * The words of the interface. The English text is the key, so English needs no list, and what has no
 * translation yet stays readable. The language is known before anything else runs, and another one
 * begins the page again. So a text can be translated anywhere, also outside of a component.
 */
/** Arabic has up to six forms after a number. */
type Forms = Partial<Record<Intl.LDMLPluralRule, string>> & { other: string }
type Words = Record<string, string | Forms>

const KEPT = 'watchbit.language'
const BACK = 'watchbit.chose-language'

const system = globalThis.navigator?.language ?? 'en'
const isArabic = (language: Language): boolean => language === 'ar' || (language === 'system' && system.startsWith('ar'))

/** The choice of the last time, because the engine answers later than the page begins. */
export function keptLanguage(): Language {
  try {
    return (localStorage.getItem(KEPT) as Language | null) ?? 'system'
  } catch {
    return 'system'
  }
}

let shown = keptLanguage()

/** Begins the page again only when the displayed language actually changes. */
export function followLanguage(language: Language, byHand: boolean): void {
  if (language === shown) return
  localStorage.setItem(KEPT, language)
  const same = isArabic(language) === isArabic(shown)
  shown = language
  if (same) return
  if (byHand) sessionStorage.setItem(BACK, 'yes')
  location.reload()
}

/** True when the page only began again for another language, so the person was in the settings. */
export const justChosen = ((): boolean => {
  try {
    const chosen = sessionStorage.getItem(BACK) !== null
    sessionStorage.removeItem(BACK)
    return chosen
  } catch {
    return false
  }
})()

export const rtl = isArabic(shown)

/** Stands between two notes. */
export const comma = rtl ? '، ' : ', '

/** The arrow keys to the next and to the last thing in a line. */
export const [onKey, backKey] = rtl ? ['ArrowLeft', 'ArrowRight'] : ['ArrowRight', 'ArrowLeft']

/** For dates. Arabic ones have the digits 0 to 9, like all other numbers here, and the usual calendar. */
export const locale = rtl ? `${system.startsWith('ar') ? system.split('-u-')[0] : 'ar-EG'}-u-ca-gregory-nu-latn` : 'en'

const words: Words = rtl ? own : {}
const engineWords: Words = rtl ? engine : {}
const rules = new Intl.PluralRules('ar')

/** Keeps a name, a number or a size in its own direction, whatever stands next to it. */
export function isolate(value: string | number): string {
  const text = String(value)
  // A number stays on one line with its unit.
  return rtl && text ? `\u2068${text.replace(/^([\d.,]+) (?=[A-Za-z°])/, '$1\u00a0')}\u2069` : text
}

const fill = (text: string, values: (string | number)[]): string =>
  text.replace(/\{(\d)\}/g, (_, index: string) => isolate(values[Number(index)] ?? ''))

const formOf = (forms: string | Forms, count: number): string =>
  typeof forms === 'string' ? forms : (forms[rules.select(count)] ?? forms.other)

/** Translates a text of the interface. {0} is the first value. */
export const t = (text: string, ...values: (string | number)[]): string => {
  const found = words[text]
  return fill(found ? formOf(found, Number(values[0]) || 0) : text, values)
}

/** One text for one thing, and another one for every other number. {0} is the number. */
export function many(count: number, one: string, other: string): string {
  const found = words[other]
  return fill(found ? formOf(found, count) : count === 1 ? one : other, [count.toLocaleString('en')])
}

/** The digits of an Arabic keyboard, as a program reads them. */
export const plainDigits = (text: string): string =>
  text.replace(/[٠-٩]/g, (digit) => String(digit.charCodeAt(0) - 0x660)).replace(/[,٫]/, '.')

/** The texts of the engine with something in them, such as "{0} is failing". */
const patterns = Object.entries(engineWords)
  .filter(([key]) => /\{\d\}/.test(key))
  .map(([key, forms]) => {
    const order = [...key.matchAll(/\{(\d)\}/g)].map(([, index]) => Number(index))
    const parts = key.split(/\{\d\}/).map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
    const having = (value: string): RegExp => new RegExp(`^${parts.join(`(${value})`)}$`, 's')
    // A value rarely has the end of a sentence in it. The name of an app can.
    return { strict: having('(?:(?![.!?…] ).)+?'), loose: having('.+?'), order, forms, length: key.length }
  })
  .sort((a, b) => b.length - a.length)

function find(text: string, how: 'strict' | 'loose'): string | undefined {
  const found = engineWords[text]
  if (found) return formOf(found, 0)
  for (const { order, forms, ...pattern } of patterns) {
    const hit = pattern[how].exec(text)
    if (!hit) continue
    const values: string[] = []
    order.forEach((index, at) => (values[index] = say(hit[at + 1]!)))
    return fill(formOf(forms, Number(values[0])), values)
  }
  return undefined
}

/** Translates the name of a part of Windows. Other names stay as they are. */
export const sayName = (name: string): string => {
  const found = Object.hasOwn(engineWords, name) ? engineWords[name] : undefined
  return typeof found === 'string' ? found : name
}

/** Translates what the engine says. It always speaks English. One text can have several sentences. */
export const say = (text: string): string => (rtl && text ? translate(text).text : text)

function translate(text: string): { text: string; known: boolean } {
  const sentences = text.split(/(?<=[.!?…]) /)
  for (const how of ['strict', 'loose'] as const) {
    for (let end = sentences.length; end > 0; end--) {
      const first = find(sentences.slice(0, end).join(' '), how)
      if (first === undefined) continue
      if (end === sentences.length) return { text: first, known: true }
      const rest = translate(sentences.slice(end).join(' '))
      if (rest.known || how === 'loose') return { text: `${first} ${rest.text}`, known: rest.known }
    }
  }
  return { text, known: false }
}
