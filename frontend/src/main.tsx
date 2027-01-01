import '@fontsource-variable/dm-sans'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './app/App'
import { rtl } from './lib/lang'
import './styles/index.css'
import { showLastLook } from './ui/useTheme'

showLastLook()
document.documentElement.dir = rtl ? 'rtl' : 'ltr'
document.documentElement.lang = rtl ? 'ar' : 'en'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
