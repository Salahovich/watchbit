import { complain } from './Toast'

/** Runs an action and shows its error, if any. Resolves to whether it worked. */
export async function run(action: () => Promise<unknown>): Promise<boolean> {
  try {
    await action()
    return true
  } catch (reason) {
    complain((reason as Error).message)
    return false
  }
}
