/** The motion of everything that is moved by code. The styles have the same values as variables. */

export const still = matchMedia('(prefers-reduced-motion: reduce)')

/** What moves to another place: fast at first, with a soft end. */
export const MOVE = { duration: 280, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' }
export const ENTER = { duration: 200, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' }
/** Settles after a small jump, for something that arrives or is done. */
export const SETTLE = {
  duration: 340,
  easing: 'linear(0, 0.137, 0.407, 0.672, 0.872, 0.993, 1.05, 1.063, 1.054, 1.037, 1.02, 1.008, 1)',
}
export const LEAVE = { duration: 120, easing: 'cubic-bezier(0.4, 0, 1, 1)' }
