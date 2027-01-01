// Puts Watchbit's website together into site/dist: landing page, self-hosted font,
// latest release metadata, and the real React frontend built as an interactive in-browser demo.
//
//   node site/build.mjs [release.json]
import { execFileSync } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const REPOSITORY = 'https://github.com/Salahovich/watchbit'
const site = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(site, '..')
const out = join(site, 'dist')

function release(path) {
  const pkg = JSON.parse(readFileSync(join(root, 'frontend/package.json'), 'utf8'))
  const fallback = {
    url: `${REPOSITORY}/releases`,
    label: `Download for Windows`,
    about: `Windows 10 and 11, 64-bit · v${pkg.version} · Installer`,
    sum: '',
    version: pkg.version,
  }
  if (!path || !existsSync(path)) return fallback
  try {
    const { tagName, publishedAt, assets = [] } = JSON.parse(readFileSync(path, 'utf8'))
    const version = /^v(\d+\.\d+\.\d+)$/.exec(tagName)?.[1]
    const exe =
      assets.find((a) => /^Watchbit-.*-windows-amd64-setup\.exe$/.test(a.name)) ??
      assets.find((a) => /^Watchbit-.*-windows-amd64\.exe$/.test(a.name))
    if (!version || !exe) return fallback
    const date = new Date(publishedAt).toLocaleDateString('en-GB', { dateStyle: 'long', timeZone: 'UTC' })
    const mb = (exe.size / 1024 ** 2).toFixed(1)
    const sum = /^sha256:([0-9a-f]{64})$/.exec(exe.digest ?? '')?.[1] ?? ''
    return {
      url: `${REPOSITORY}/releases/download/v${version}/${exe.name}`,
      label: `Download Watchbit ${version}`,
      about: `Windows 10 and 11, 64-bit · Installer · ${mb} MB · ${date}`,
      sum,
      version,
    }
  } catch {
    return fallback
  }
}

const facts = release(process.argv[2])
rmSync(out, { recursive: true, force: true })
mkdirSync(join(out, 'fonts'), { recursive: true })
mkdirSync(join(out, 'images'), { recursive: true })

const html = readFileSync(join(site, 'index.html'), 'utf8')
  .replaceAll('{{repository}}', REPOSITORY)
  .replaceAll('{{download}}', facts.url)
  .replaceAll('{{label}}', facts.label)
  .replaceAll('{{about}}', facts.about)
  .replaceAll('{{sum}}', facts.sum)
  .replaceAll('{{version}}', facts.version)

if (html.includes('{{')) throw new Error('site/index.html still contains an unresolved placeholder')
writeFileSync(join(out, 'index.html'), html)

for (const folder of ['styles', 'scripts']) {
  cpSync(join(site, folder), join(out, folder), { recursive: true })
}
cpSync(join(root, 'frontend/public/mark.svg'), join(out, 'images/mark.svg'))
cpSync(join(site, 'images'), join(out, 'images'), { recursive: true })
cpSync(
  join(root, 'frontend/node_modules/@fontsource-variable/dm-sans/files/dm-sans-latin-wght-normal.woff2'),
  join(out, 'fonts/dm-sans.woff2'),
)

// Build the real React interface in sample mode into site/dist/demo for the live interactive stage.
execFileSync(
  process.execPath,
  [
    join(root, 'frontend/node_modules/vite/bin/vite.js'),
    'build',
    '--base',
    './',
    '--outDir',
    join(out, 'demo'),
    '--emptyOutDir',
    '--logLevel',
    'warn',
  ],
  { cwd: join(root, 'frontend'), stdio: 'inherit' },
)

console.log(`site/dist built cleanly. ${facts.about}`)
