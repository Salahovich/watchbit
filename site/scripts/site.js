// Syncs palette & light/dark theme across the landing page and embedded live demo,
// handles demo preset switching, and wires SHA-256 copy feedback.
const root = document.documentElement
const frame = document.getElementById('demo-frame')
const dots = [...document.querySelectorAll('.palette-dots button')]
const themeToggle = document.getElementById('theme-toggle')

function syncDemo() {
  try {
    const doc = frame?.contentDocument?.documentElement
    if (!doc) return
    const palette = root.dataset.palette || 'watchbit'
    const theme = root.dataset.theme || 'dark'
    doc.dataset.palette = palette
    doc.style.colorScheme = theme
  } catch {
    // Ignore if iframe is not yet loaded.
  }
}

function setPalette(name) {
  root.dataset.palette = name
  for (const btn of dots) {
    btn.setAttribute('aria-checked', String(btn.dataset.pick === name))
  }
  localStorage.setItem('watchbit-site-palette', name)
  syncDemo()
}

function setTheme(mode) {
  root.dataset.theme = mode
  localStorage.setItem('watchbit-site-theme', mode)
  syncDemo()
}

const savedPalette = localStorage.getItem('watchbit-site-palette')
if (savedPalette) setPalette(savedPalette)
const savedTheme = localStorage.getItem('watchbit-site-theme')
if (savedTheme === 'light' || savedTheme === 'dark') {
  setTheme(savedTheme)
} else if (matchMedia('(prefers-color-scheme: light)').matches) {
  setTheme('light')
}

for (const btn of dots) {
  btn.addEventListener('click', () => setPalette(btn.dataset.pick))
}

themeToggle?.addEventListener('click', () => {
  setTheme(root.dataset.theme === 'light' ? 'dark' : 'light')
})

frame?.addEventListener('load', () => {
  syncDemo()
  // Re-apply once React mounts and runs useTheme on its initial sample state.
  setTimeout(syncDemo, 300)
})

const chips = [...document.querySelectorAll('.demo-chip[data-demo]')]
for (const chip of chips) {
  chip.addEventListener('click', () => {
    for (const other of chips) other.classList.toggle('is-active', other === chip)
    if (frame) frame.src = chip.dataset.demo
  })
}

// The demo keeps its language itself, and has one from its beginning to its end.
const language = document.getElementById('demo-language')
const demoLanguage = () => (frame?.contentDocument?.documentElement.lang === 'ar' ? 'ar' : 'en')
frame?.addEventListener('load', () => {
  const arabic = demoLanguage() === 'ar'
  language.textContent = arabic ? 'English' : 'العربية'
  language.lang = arabic ? 'en' : 'ar'
})
language?.addEventListener('click', () => {
  localStorage.setItem('watchbit.language', demoLanguage() === 'ar' ? 'en' : 'ar')
  frame.contentWindow.location.reload()
})

const shaBtn = document.querySelector('.sha-pill')
const shaShort = document.getElementById('sha-short')
const sha = shaBtn?.dataset.sha?.trim()
if (sha && shaBtn && shaShort) {
  shaShort.textContent = `${sha.slice(0, 12)}…`
  shaBtn.hidden = false
  shaBtn.title = `Copy SHA-256: ${sha}`
  shaBtn.addEventListener('click', async () => {
    await navigator.clipboard.writeText(sha)
    const prev = shaShort.textContent
    shaShort.textContent = 'Copied!'
    setTimeout(() => {
      shaShort.textContent = prev
    }, 1500)
  })
}
