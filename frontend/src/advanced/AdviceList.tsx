import { Lightbulb, Sparkles, TriangleAlert } from 'lucide-react'
import { backend } from '../backend'
import type { Advice } from '../lib/advice'
import { t } from '../lib/lang'
import { run } from '../ui/run'
import { Card } from './Card'

/** What is worth doing, in one card. */
export function AdviceList({ list }: { list: Advice[] }) {
  if (!list.length) return null
  return (
    <Card wide icon={Sparkles} title={t('Worth doing')}>
      <ul className="advice">
        {list.map(({ id, serious, title, detail, place }) => {
          const Icon = serious ? TriangleAlert : Lightbulb
          return (
            <li key={id} data-serious={serious}>
              <Icon size={18} aria-hidden />
              <div>
                <h3>{title}</h3>
                <p>{detail}</p>
              </div>
              {place && (
                <button className="button" onClick={() => void run(() => backend.open(place.to))}>
                  {place.name}
                </button>
              )}
            </li>
          )
        })}
      </ul>
    </Card>
  )
}
