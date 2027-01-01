import { Cable, Network, Router, Wifi } from 'lucide-react'
import type { Live } from '../backend/types'
import { formatDelay, formatLink } from '../lib/format'
import { delayText } from '../lib/heat'
import { t } from '../lib/lang'
import { Card, Fact } from './Card'

/** How good the way to the internet is. */
export function Connection({ live: { ping, router, link } }: { live: Live }) {
  return (
    <Card icon={Network} title={t('Network')}>
      <Fact icon={Wifi} name={t('Internet delay')} note={delayText(ping)} value={formatDelay(ping)} />
      <Fact icon={Router} name={t('Delay to your router')} note={routerText(ping, router)} value={formatDelay(router)} />
      <Fact
        icon={Cable} name={t('Connection speed')} value={link > 0 ? formatLink(link) : '–'}
        note={link > 0 ? t('To your router. Your internet plan may be slower.') : t('No connection')}
      />
    </Card>
  )
}

/** The router is close, so a slow one means that the problem is at home. */
function routerText(ping: number, router: number): string {
  if (router === 0) return t('Not measured yet.')
  if (router < 0) return ping > 0 ? t('It does not answer such questions, which is normal for some.') : t('Look at the cable, the Wi-Fi or the router.')
  return router < 10 ? t('Your home network is quick.') : t('Your home network is slow. A cable or a place closer to the router helps.')
}
