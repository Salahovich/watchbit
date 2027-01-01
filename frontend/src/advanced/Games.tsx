import { Gamepad2 } from 'lucide-react'
import { backend } from '../backend'
import type { Game, Live } from '../backend/types'
import { formatBytes, formatHeat, formatLong, formatPercent, formatWhen } from '../lib/format'
import { t } from '../lib/lang'
import { AppIcon } from '../ui/AppIcon'
import { useAsk } from '../ui/useAsk'
import { usePulse } from '../ui/usePulse'
import { Card } from './Card'
import { startSensors } from './Heat'

const FEW = 6

/** What was played, and how well the computer did. */
export function Games({ live: { game }, frames, again }: { live: Live; frames: boolean; again: () => void }) {
  const pulse = usePulse(60)
  const { answer } = useAsk(() => backend.games(), String(pulse))
  const allow = (): Promise<void> =>
    startSensors(t('Windows only lets an administrator count the pictures that a game shows. Watchbit does not touch the game. It works until you quit Watchbit.'), again)
  return (
    <Card
      wide icon={Gamepad2} title={t('Games')}
      side={
        frames ? (
          <small>{t('Played for five minutes or more, in the last 30 days')}</small>
        ) : (
          <button className="text-button" onClick={() => void allow()}>
            {t('Measure FPS')}
          </button>
        )
      }
    >
      {answer?.length === 0 && <p>{t('Nothing yet. A game appears here after you have played it while Watchbit ran.')}</p>}
      {answer && answer.length > 0 && (
        <div className="games" role="table" aria-label={t('Games')}>
          <div className="game-line game-heads" role="row">
            <span role="columnheader">{t('Name')}</span>
            <span role="columnheader">{t('Played')}</span>
            <span role="columnheader" title={t('Frames per second, over the whole game')}>{t('Average FPS')}</span>
            <span role="columnheader" title={t('The graphics card, on average')}>{t('GPU')}</span>
            <span role="columnheader" title={t('The most memory it has used')}>{t('Memory')}</span>
            <span role="columnheader" title={t('The hottest moment of the graphics card')}>{t('Hottest')}</span>
          </div>
          {answer.slice(0, FEW).map((one) => (
            <Row key={`${one.id} ${one.from}`} game={one} now={one.id === game} />
          ))}
        </div>
      )}
    </Card>
  )
}

function Row({ game: { id, name, from, to, gpu, memory, gpuHeat, fps }, now }: { game: Game; now: boolean }) {
  // One that was played a moment ago and is still open goes on.
  const goesOn = now && Date.now() / 1000 - to < 120
  return (
    <div className="row game-line" role="row">
      <span className="app-name" role="cell">
        <AppIcon id={id} size={24} />
        <span>
          <strong title={name}>{name}</strong>
          <small>{goesOn ? t('Now') : formatWhen(from * 1000)}</small>
        </span>
      </span>
      <span role="cell">{formatLong(to - from)}</span>
      <span role="cell">{fps > 0 ? Math.round(fps) : '–'}</span>
      <span role="cell">{formatPercent(gpu)}</span>
      <span role="cell">{formatBytes(memory)}</span>
      <span role="cell">{formatHeat(gpuHeat)}</span>
    </div>
  )
}
